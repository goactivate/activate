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

package kms

import (
	"context"
	"io"
	"log/slog"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/goactivate/activate/services/kms/wire"
	"github.com/goactivate/activate/services/productdb"
)

func quietLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

// newTestHandler builds a handler that answers with the given settings. It does
// not wait before v4 replies, which would otherwise add a real second to every
// v4 test.
func newTestHandler(s Settings, rec Recorder) *Handler {
	h := NewHandler(productdb.MustLoad(), func() Settings { return s }, rec, quietLogger())
	h.v4Delay = 0
	return h
}

// recordingStore captures activations so tests can assert persistence is wired
// up without touching a database.
type recordingStore struct {
	mu   sync.Mutex
	seen []Exchange
}

func (s *recordingStore) Record(_ context.Context, e Exchange) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seen = append(s.seen, e)
}

func (s *recordingStore) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.seen)
}

func (s *recordingStore) last() Exchange {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.seen) == 0 {
		return Exchange{}
	}
	return s.seen[len(s.seen)-1]
}

// TestProtocolRoundTrip is the load-bearing test: for each protocol version it
// builds a real request, runs it through the handler, and verifies the response
// decrypts and validates client-side.
func TestProtocolRoundTrip(t *testing.T) {
	db := productdb.MustLoad()

	for _, version := range []uint16{4, 5, 6} {
		t.Run("v"+strconv.Itoa(int(version)), func(t *testing.T) {
			store := &recordingStore{}
			h := newTestHandler(DefaultSettings(), store)

			req, err := NewRequest(db, RequestOptions{Version: version, MachineName: "TEST-PC"})
			if err != nil {
				t.Fatalf("NewRequest: %v", err)
			}

			stub, err := EncodeRequest(req)
			if err != nil {
				t.Fatalf("EncodeRequest: %v", err)
			}

			respStub, err := h.Handle(context.Background(), stub, "192.0.2.10")
			if err != nil {
				t.Fatalf("Handle: %v", err)
			}

			detail, err := DecodeResponse(respStub, req)
			if err != nil {
				t.Fatalf("DecodeResponse: %v", err)
			}
			resp := detail.Response

			if resp.ClientMachineID != req.ClientMachineID {
				t.Errorf("client machine id not echoed: got %s, want %s", resp.ClientMachineID, req.ClientMachineID)
			}
			if resp.ResponseTime != req.RequestTime {
				t.Errorf("response time not echoed: got %d, want %d", resp.ResponseTime, req.RequestTime)
			}
			if resp.VersionMajor != req.VersionMajor || resp.VersionMinor != req.VersionMinor {
				t.Errorf("version not echoed: got %d.%d", resp.VersionMajor, resp.VersionMinor)
			}
			if resp.CurrentClientCount < req.RequiredClientCount {
				t.Errorf("client count %d is below the required %d; the client would refuse to activate",
					resp.CurrentClientCount, req.RequiredClientCount)
			}
			if resp.VLActivationInterval != DefaultActivationInterval {
				t.Errorf("activation interval = %d, want %d", resp.VLActivationInterval, DefaultActivationInterval)
			}
			if resp.VLRenewalInterval != DefaultRenewalInterval {
				t.Errorf("renewal interval = %d, want %d", resp.VLRenewalInterval, DefaultRenewalInterval)
			}
			assertEPID(t, resp.KMSEpid)

			switch version {
			case 4:
				if !detail.HashVerified {
					t.Error("v4 response hash did not verify")
				}
			case 6:
				if !detail.HMACVerified {
					t.Error("v6 response HMAC did not verify")
				}
				if len(detail.HWID) != hwidSize {
					t.Errorf("v6 HWID is %d bytes, want %d", len(detail.HWID), hwidSize)
				}
			}

			if store.count() != 1 {
				t.Fatalf("store recorded %d exchanges, want 1", store.count())
			}
			e := store.last()
			if e.Problem != "" {
				t.Errorf("problem = %q, want none", e.Problem)
			}
			if e.Protocol != "v"+strconv.Itoa(int(version)) || e.MachineName != "TEST-PC" || e.ClientMachineID != req.ClientMachineID {
				t.Errorf("recorded %+v, which is not the request sent", e)
			}
			if e.EPID != resp.KMSEpid || e.ClientCount != resp.CurrentClientCount {
				t.Errorf("recorded ePID %q and count %d, answered %q and %d", e.EPID, e.ClientCount, resp.KMSEpid, resp.CurrentClientCount)
			}
		})
	}
}

var epidPattern = regexp.MustCompile(`^\d{5}-\d{5}-\d{3}-\d{6}-\d{2}-\d+-\d{4,5}\.0000-\d{7}$`)

func assertEPID(t *testing.T, epid string) {
	t.Helper()

	if !epidPattern.MatchString(epid) {
		t.Errorf("ePID %q does not match the expected shape", epid)
		return
	}

	parts := strings.Split(epid, "-")
	if got := parts[4]; got != "03" {
		t.Errorf("license channel = %q, want %q (volume)", got, "03")
	}
	if got := parts[5]; got != strconv.Itoa(DefaultLCID) {
		t.Errorf("LCID = %q, want %d", got, DefaultLCID)
	}
}

// TestServerEndToEnd drives the real TCP listener: bind handshake, then an
// activation request, exactly as a Windows client would.
func TestServerEndToEnd(t *testing.T) {
	db := productdb.MustLoad()
	store := &recordingStore{}

	// Port 0 lets the OS pick a free port.
	srv := NewServer("127.0.0.1:0", newTestHandler(DefaultSettings(), store), quietLogger())

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	srv.Start(ctx)
	status := srv.Status()
	if !status.Listening {
		t.Fatalf("not listening: %v", status.Err)
	}
	t.Cleanup(func() {
		shutdownCtx, done := context.WithTimeout(context.Background(), 5*time.Second)
		defer done()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			t.Errorf("Shutdown: %v", err)
		}
	})

	addr := status.Addr

	for _, version := range []uint16{4, 5, 6} {
		t.Run("v"+strconv.Itoa(int(version)), func(t *testing.T) {
			dialCtx, done := context.WithTimeout(context.Background(), 10*time.Second)
			defer done()

			result, err := Activate(dialCtx, addr, db, RequestOptions{
				Version:     version,
				MachineName: "E2E-PC",
			})
			if err != nil {
				t.Fatalf("Activate: %v", err)
			}

			if !result.BoundOK {
				t.Error("bind was not accepted")
			}
			if result.Detail.Response.ClientMachineID != result.Request.ClientMachineID {
				t.Error("client machine id not echoed over the wire")
			}
			assertEPID(t, result.Detail.Response.KMSEpid)
		})
	}

	if store.count() != 3 {
		t.Errorf("store recorded %d exchanges, want 3", store.count())
	}
}

// TestKeptEPID checks that the kept identity's ePID is answered for its own
// application, instead of one made up for the request.
func TestKeptEPID(t *testing.T) {
	const kept = "06401-00206-471-111111-03-1033-19041.0000-1932025"

	settings := DefaultSettings()
	settings.EPIDWindows = kept
	settings.EPIDOffice = "03612-00206-679-551328-03-1033-26100.0000-0892025"

	db := productdb.MustLoad()
	h := newTestHandler(settings, nil)

	req, err := NewRequest(db, RequestOptions{Version: 6})
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	stub, _ := EncodeRequest(req)

	respStub, err := h.Handle(context.Background(), stub, "127.0.0.1")
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	detail, err := DecodeResponse(respStub, req)
	if err != nil {
		t.Fatalf("DecodeResponse: %v", err)
	}

	if detail.Response.KMSEpid != kept {
		t.Errorf("ePID = %q, want the kept %q", detail.Response.KMSEpid, kept)
	}
}

func TestClientCount(t *testing.T) {
	cases := []struct {
		name       string
		configured int
		required   uint32
		want       uint32
	}{
		{"zero doubles the requirement", 0, 25, 50},
		{"negative is treated as zero", -5, 25, 50},
		{"below minimum is raised", 10, 25, 26},
		{"between minimum and target passes through", 30, 25, 30},
		{"at target passes through", 50, 25, 50},
		{"above target is capped", 500, 25, 50},
		{"server SKU threshold", 0, 5, 10},
	}

	h := newTestHandler(DefaultSettings(), nil)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := h.clientCount(tc.required, tc.configured); got != tc.want {
				t.Errorf("clientCount(%d) = %d, want %d", tc.required, got, tc.want)
			}
		})
	}
}

// TestRejectsUnsupportedVersion checks an unknown version fails cleanly rather
// than producing a garbage response.
func TestRejectsUnsupportedVersion(t *testing.T) {
	h := newTestHandler(DefaultSettings(), nil)

	stub := make([]byte, 64)
	// versionMajor lives at offset 10.
	stub[10] = 9

	if _, err := h.Handle(context.Background(), stub, "127.0.0.1"); err == nil {
		t.Error("expected an error for protocol version 9, got nil")
	}
}

func TestRejectsTruncatedRequest(t *testing.T) {
	h := newTestHandler(DefaultSettings(), nil)

	for _, size := range []int{0, 4, 11} {
		if _, err := h.Handle(context.Background(), make([]byte, size), "127.0.0.1"); err == nil {
			t.Errorf("size %d: expected an error, got nil", size)
		}
	}
}

// TestWrongKeyIsRejected feeds a v6-encrypted request to the v5 path. It must
// fail rather than silently decode garbage.
// Every request is encrypted under fresh random salts, so one wrong-key request
// says little: noise passes the padding check about one time in 256. Many
// requests, each relabelled as v5 so the server uses the wrong key and
// variant, catch that.
func TestWrongKeyIsRejected(t *testing.T) {
	db := productdb.MustLoad()
	h := newTestHandler(DefaultSettings(), nil)

	for range 256 {
		req, err := NewRequest(db, RequestOptions{Version: 6})
		if err != nil {
			t.Fatalf("NewRequest: %v", err)
		}
		stub, err := EncodeRequest(req)
		if err != nil {
			t.Fatalf("EncodeRequest: %v", err)
		}
		stub[10] = 5

		if _, err := h.Handle(context.Background(), stub, "127.0.0.1"); err == nil {
			t.Fatal("a v6 payload decrypted under the v5 key was accepted")
		}
	}
}

func TestRequestEncodeDecodeRoundTrip(t *testing.T) {
	db := productdb.MustLoad()

	req, err := NewRequest(db, RequestOptions{
		Version:       6,
		MachineName:   "WORKSTATION-01",
		LicenseStatus: wire.StatusOOBGrace,
	})
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}

	back, err := wire.DecodeRequest(req.Encode())
	if err != nil {
		t.Fatalf("DecodeRequest: %v", err)
	}

	if back.MachineName != req.MachineName {
		t.Errorf("machine name = %q, want %q", back.MachineName, req.MachineName)
	}
	if back.ClientMachineID != req.ClientMachineID {
		t.Errorf("client machine id = %s, want %s", back.ClientMachineID, req.ClientMachineID)
	}
	if back.ApplicationID != req.ApplicationID {
		t.Errorf("application id = %s, want %s", back.ApplicationID, req.ApplicationID)
	}
	if back.SKUID != req.SKUID {
		t.Errorf("sku id = %s, want %s", back.SKUID, req.SKUID)
	}
	if back.RequestTime != req.RequestTime {
		t.Errorf("request time = %d, want %d", back.RequestTime, req.RequestTime)
	}
	if back.RequiredClientCount != req.RequiredClientCount {
		t.Errorf("required client count = %d, want %d", back.RequiredClientCount, req.RequiredClientCount)
	}
}

// TestUnicodeMachineName covers non-ASCII hostnames, which are UTF-16LE encoded
// in a fixed-width field.
func TestUnicodeMachineName(t *testing.T) {
	for _, name := range []string{"PC-ÅÄÖ", "机器-01", "Ωmega"} {
		req := &wire.Request{MachineName: name, VersionMajor: 6}
		back, err := wire.DecodeRequest(req.Encode())
		if err != nil {
			t.Fatalf("%q: DecodeRequest: %v", name, err)
		}
		if back.MachineName != name {
			t.Errorf("machine name = %q, want %q", back.MachineName, name)
		}
	}
}

func TestEPIDVariesAcrossRequests(t *testing.T) {
	key := productdb.MustLoad().HostKey(AppWindows)

	seen := make(map[string]struct{})
	for i := 0; i < 50; i++ {
		seen[GenerateEPID(key, DefaultLCID)] = struct{}{}
	}

	// The serial is drawn from a wide range, so repeats across 50 draws would
	// mean the randomness is not being applied.
	if len(seen) < 2 {
		t.Error("GenerateEPID produced the same ePID every time")
	}
}

// TestEPIDIsAllOfAPiece checks that every part of a made-up ePID comes from
// its host key: the group, a serial in the key's range, a build the key
// installs on with that build's platform, and a day after both came out.
func TestEPIDIsAllOfAPiece(t *testing.T) {
	db := productdb.MustLoad()
	for _, app := range db.Applications {
		key := app.HostKey
		t.Run(app.Name, func(t *testing.T) {
			for i := 0; i < 50; i++ {
				epid := GenerateEPID(key, DefaultLCID)
				assertEPID(t, epid)

				parts := strings.Split(epid, "-")
				number := func(s string) int {
					n, err := strconv.Atoi(s)
					if err != nil {
						t.Fatalf("%s: %q is not a number", epid, s)
					}
					return n
				}
				if group := number(parts[1]); group != key.Group {
					t.Fatalf("%s: group %d, want %d", epid, group, key.Group)
				}
				if serial := number(parts[2] + parts[3]); serial < key.First || serial > key.Last {
					t.Fatalf("%s: serial %d is outside %d to %d", epid, serial, key.First, key.Last)
				}
				day, year := number(parts[7][:3]), number(parts[7][3:])
				activated := time.Date(year, time.January, 1+day, 0, 0, 0, 0, time.UTC)

				platform, build := number(parts[0]), number(strings.TrimSuffix(parts[6], ".0000"))
				found := false
				for _, b := range key.Builds {
					if b.Number == build && b.Platform == platform {
						found = true
						if activated.Before(b.Released) {
							t.Fatalf("%s: activated before build %d came out", epid, build)
						}
					}
				}
				if !found {
					t.Fatalf("%s: build %d on platform %d is not one %s installs on", epid, build, platform, key.Name)
				}
				if activated.Before(key.Released) {
					t.Fatalf("%s: activated before %s came out", epid, key.Name)
				}
			}
		})
	}
}

// TestEPIDForUnknownApplication checks that an application the product file
// does not list is still given a well-formed ePID, from Windows's host key.
func TestEPIDForUnknownApplication(t *testing.T) {
	db := productdb.MustLoad()
	unknown := uuid.MustParse("deadbeef-0000-0000-0000-000000000000")

	epid := GenerateEPID(db.HostKey(unknown), DefaultLCID)
	assertEPID(t, epid)
	if group := strings.Split(epid, "-")[1]; group != "00206" {
		t.Errorf("group = %s, want Windows's, 00206", group)
	}
}
