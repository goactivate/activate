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

// Package server is how Activate stands: whether it is answering machines,
// and where, what it holds, and its test of itself.
package server

import (
	"context"
	"time"

	"github.com/goactivate/activate/api/v1/views"
	"github.com/goactivate/activate/services/kms"
	"github.com/goactivate/activate/services/machines"
	"github.com/goactivate/activate/services/selftest"
	"github.com/goactivate/activate/services/settings"
)

// Handler serves the server's paths.
type Handler struct {
	kms      *kms.Server
	settings *settings.Service
	machines *machines.Service
	tester   *selftest.Tester
	version  string
	started  time.Time
	timeZone string
}

// NewHandler returns the handler. version and started are the running
// program's, for the overview's "Up 12 days" and "Activate 1.0.0", and
// timeZone names the zone the server keeps its calendar in.
func NewHandler(kmsServer *kms.Server, settingsService *settings.Service, machinesService *machines.Service, tester *selftest.Tester, version string, started time.Time, timeZone string) *Handler {
	return &Handler{
		kms:      kmsServer,
		settings: settingsService,
		machines: machinesService,
		tester:   tester,
		version:  version,
		started:  started,
		timeZone: timeZone,
	}
}

// statusResponse is how the server stands.
type statusResponse struct {
	// Answering is true while machines are being answered.
	Answering bool `json:"answering"`
	// Listen is the address the KMS port is on, as KMS_ADDR sets it, and
	// Port the port alone.
	Listen string `json:"listen"`
	Port   int    `json:"port"`
	// Since is when it last started answering, or stopped.
	Since time.Time `json:"since"`
	// Problem says, in words, why it is not answering, and PortTaken whether
	// that is another program on the port, which the overview names.
	Problem   string `json:"problem"`
	PortTaken bool   `json:"port_taken"`

	Version string    `json:"version"`
	Started time.Time `json:"started"`
	// TimeZone is the IANA name of the zone the server keeps its calendar in,
	// so a page shows times as the server counts days. Empty when the server
	// does not know the name of its own zone, and the page uses the
	// browser's.
	TimeZone string `json:"time_zone"`
	// LastRequest is when the newest KMS request came; null before the first.
	LastRequest *time.Time `json:"last_request"`

	Reach  reach        `json:"reach"`
	Counts views.Counts `json:"counts"`
}

// reach is how machines reach Activate, as Settings › Server has it: the
// address, port and domain put into every command a page shows.
type reach struct {
	// Address is empty until it is set; a page then uses the name it was
	// itself opened by.
	Address string `json:"address"`
	Port    int    `json:"port"`
	Domain  string `json:"domain"`
}

// testResult is one exchange of the test of the server.
type testResult struct {
	Protocol string `json:"protocol"`
	Product  string `json:"product"`
	Passed   bool   `json:"passed"`
	Checked  string `json:"checked"`
	Problem  string `json:"problem"`
	Count    uint32 `json:"count"`
	EPID     string `json:"epid"`
	HWID     string `json:"hwid"`
	// ElapsedMicros is how long the exchange took, connecting included.
	ElapsedMicros int64 `json:"elapsed_us"`
}

// status builds the body every one of the server's paths answers with but the
// test, from the KMS port's status st.
func (h *Handler) status(ctx context.Context, st kms.Status) (statusResponse, error) {
	now := time.Now()
	counts, err := h.machines.Count(ctx, now)
	if err != nil {
		return statusResponse{}, err
	}
	last, ok, err := h.machines.LastAt(ctx)
	if err != nil {
		return statusResponse{}, err
	}
	set := h.settings.Get()

	out := statusResponse{
		Answering: st.Listening,
		Listen:    st.Addr,
		Port:      st.Port(),
		Since:     st.Since,
		Problem:   st.Problem(),
		PortTaken: st.PortTaken(),
		Version:   h.version,
		Started:   h.started,
		TimeZone:  h.timeZone,
		Reach:     reach{Address: set.Address, Port: set.Port, Domain: set.Domain},
		Counts:    views.CountsOf(counts),
	}
	if ok {
		out.LastRequest = &last
	}
	return out, nil
}

func testResults(results []selftest.Result) []testResult {
	out := make([]testResult, 0, len(results))
	for _, r := range results {
		out = append(out, testResult{
			Protocol:      r.Protocol,
			Product:       r.Product,
			Passed:        r.Passed,
			Checked:       r.Checked,
			Problem:       r.Problem,
			Count:         r.Count,
			EPID:          r.EPID,
			HWID:          r.HWID,
			ElapsedMicros: r.Elapsed.Microseconds(),
		})
	}
	return out
}
