// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/goactivate/activate/api"
	v1 "github.com/goactivate/activate/api/v1"
	"github.com/goactivate/activate/config"
	"github.com/goactivate/activate/migrations"
	"github.com/goactivate/activate/services/connect"
	"github.com/goactivate/activate/services/events"
	"github.com/goactivate/activate/services/kms"
	"github.com/goactivate/activate/services/machines"
	"github.com/goactivate/activate/services/productdb"
	"github.com/goactivate/activate/services/products"
	"github.com/goactivate/activate/services/selftest"
	"github.com/goactivate/activate/services/settings"
	"github.com/goactivate/activate/testsupport"
)

// Products the tests ask for, by SKU ID, and the groups they count in.
var (
	windowsPro     = uuid.MustParse("2de67392-b7a7-462a-b1ca-108dd189f588")
	windowsGroup   = uuid.MustParse("58e2134f-8e11-4d17-9cb2-91069c151148")
	officeProPlus  = uuid.MustParse("b322da9c-a2e2-4058-9e4e-f59a6970bd69")
	office2013     = uuid.MustParse("e6a6f1bf-9d40-40c3-aa9f-c77ba21578c0")
	unknownProduct = uuid.MustParse("00000000-0000-4000-8000-00000000beef")
)

// stack is the whole API, as main builds it, over a database of its own and
// with a KMS port on a port of its own.
type stack struct {
	t        *testing.T
	engine   *gin.Engine
	machines *machines.Service
	settings *settings.Service
	kms      *kms.Server
	broker   *events.Broker
	resolver *resolver
	stopping chan struct{}
}

// newStack builds the API with its KMS port on a free port of loopback.
func newStack(t *testing.T) *stack {
	t.Helper()
	return newStackOn(t, "127.0.0.1:0")
}

// newStackOn builds the API with its KMS port on kmsAddr.
func newStackOn(t *testing.T, kmsAddr string) *stack {
	t.Helper()
	gin.SetMode(gin.TestMode)
	ctx := context.Background()
	log := testsupport.Logger()

	gdb := testsupport.OpenDB(t)
	if err := migrations.Run(gdb); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	productDB := productdb.MustLoad()
	broker := events.New()
	set := settings.New(gdb, productDB, broker, log)
	if err := set.Load(ctx); err != nil {
		t.Fatalf("load settings: %v", err)
	}
	catalog := products.New(productDB)
	// The recorder is not started, so a request is written down before the
	// KMS port's answer returns, and a test that asks can count on it.
	ms := machines.New(gdb, catalog, broker, log)

	kmsServer := kms.NewServer(kmsAddr, kms.NewHandler(productDB, set.KMS, ms, log), log)
	kmsCtx, stopKMS := context.WithCancel(ctx)
	kmsServer.Start(kmsCtx)
	t.Cleanup(func() {
		stopKMS()
		shutdown, done := context.WithTimeout(context.Background(), 5*time.Second)
		defer done()
		_ = kmsServer.Shutdown(shutdown)
	})

	cfg := config.Config{
		App:      config.AppConfig{Env: config.EnvDevelopment, Version: "1.2.3", LogLevel: slog.LevelInfo},
		Server:   config.ServerConfig{Addr: ":8080", KMSAddr: kmsAddr},
		Database: config.DatabaseConfig{Name: "/data/activate.db"},
	}
	s := &stack{
		t:        t,
		machines: ms,
		settings: set,
		kms:      kmsServer,
		broker:   broker,
		resolver: &resolver{},
		stopping: make(chan struct{}),
	}
	deps := api.Deps{
		Config: cfg,
		Log:    log,
		DB:     gdb,
		V1: v1.Deps{
			Config:   cfg,
			Log:      log,
			Started:  time.Now().Add(-time.Hour),
			Location: time.UTC,
			Stopping: s.stopping,
			KMS:      kmsServer,
			Settings: set,
			Machines: ms,
			Catalog:  catalog,
			SelfTest: selftest.New(productDB, kmsServer.Status),
			Connect:  connect.New(s.resolver),
			Events:   broker,
		},
	}
	s.engine = gin.New()
	api.RegisterAPI(s.engine, deps)
	api.RegisterFallback(s.engine, deps)
	return s
}

// call makes a request of the API as the web interface does, from its own
// page, and returns the response.
func (s *stack) call(method, path string, body any) *httptest.ResponseRecorder {
	s.t.Helper()
	var reader *bytes.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			s.t.Fatal(err)
		}
		reader = bytes.NewReader(data)
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequestWithContext(s.t.Context(), method, "http://kms.example:8080"+path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	w := httptest.NewRecorder()
	s.engine.ServeHTTP(w, req)
	return w
}

// get makes a GET and decodes its answer into out, failing the test unless it
// is a 200.
func (s *stack) get(path string, out any) {
	s.t.Helper()
	w := s.call(http.MethodGet, path, nil)
	if w.Code != http.StatusOK {
		s.t.Fatalf("GET %s = %d %s", path, w.Code, w.Body)
	}
	if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
		s.t.Fatalf("GET %s: %v in %s", path, err, w.Body)
	}
}

// write writes exchanges down, as the KMS port does.
func (s *stack) write(exchanges ...kms.Exchange) {
	s.t.Helper()
	for _, e := range exchanges {
		if err := s.machines.Write(context.Background(), e); err != nil {
			s.t.Fatalf("write %s: %v", e.MachineName, err)
		}
	}
}

// errorBody is the API's error shape, as a test reads it.
type errorBody struct {
	Error   string         `json:"error"`
	Code    string         `json:"code"`
	Details map[string]any `json:"details"`
}

// refused fails the test unless w is an error with the status and code
// given, and returns it.
func refused(t *testing.T, w *httptest.ResponseRecorder, status int, code string) errorBody {
	t.Helper()
	var e errorBody
	if w.Code != status || json.Unmarshal(w.Body.Bytes(), &e) != nil || e.Code != code {
		t.Fatalf("= %d %s, want %d %s", w.Code, w.Body, status, code)
	}
	return e
}

// windowsAsks is a Windows 10/11 Pro request from name, at at, with its clock
// skew off the server's. A clock more than four hours off is a request the KMS
// port marks as one, as it does.
func windowsAsks(name string, at time.Time, skew time.Duration) kms.Exchange {
	problem := ""
	if skew > kms.MaxClockSkew || skew < -kms.MaxClockSkew {
		problem = kms.ProblemClock
	}
	return kms.Exchange{
		Problem:             problem,
		At:                  at,
		RemoteIP:            "10.0.0.21",
		Protocol:            "v6",
		MachineName:         name,
		ClientMachineID:     uuid.NewSHA1(uuid.NameSpaceOID, []byte(name)),
		ApplicationID:       kms.AppWindows,
		KMSCountedID:        windowsGroup,
		SKUID:               windowsPro,
		LicenseStatus:       2,
		RequiredClientCount: 25,
		ClientTime:          at.Add(skew),
		EPID:                "06401-00206-551-123456-03-1033-26100.0000-0012026",
		ClientCount:         50,
		ActivationInterval:  120,
		RenewalInterval:     10080,
		HWID:                []byte{0x36, 0x4f, 0x46, 0x3a, 0x88, 0x63, 0xd3, 0x5f},
		Elapsed:             3 * time.Millisecond,
	}
}

// officeAsks is an Office Professional Plus 2013 request from name, at at.
func officeAsks(name string, at time.Time) kms.Exchange {
	e := windowsAsks(name, at, 0)
	e.Protocol = "v5"
	e.ApplicationID = kms.AppOffice
	e.KMSCountedID = office2013
	e.SKUID = officeProPlus
	e.RequiredClientCount = 5
	e.ClientCount = 10
	e.HWID = nil
	return e
}

// knock is a connection to the KMS port that was not a KMS request.
func knock(address string, at time.Time) kms.Exchange {
	return kms.Exchange{At: at, RemoteIP: address, Problem: kms.ProblemNotKMS}
}

// resolver answers DNS lookups for the tests: records under one name, or a
// failure.
type resolver struct {
	name    string
	records []*net.SRV
	err     error
}

func (r *resolver) LookupSRV(_ context.Context, service, proto, name string) (string, []*net.SRV, error) {
	if r.err != nil {
		return "", nil, r.err
	}
	if service != "vlmcs" || proto != "tcp" || name != r.name {
		return "", nil, &net.DNSError{Err: "no such host", Name: name, IsNotFound: true}
	}
	return "_vlmcs._tcp." + name + ".", r.records, nil
}

func contains(s, sub string) bool { return strings.Contains(s, sub) }

func newRecorder() *httptest.ResponseRecorder { return httptest.NewRecorder() }
