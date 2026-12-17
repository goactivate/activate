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
	"encoding/csv"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

// request is a request as the list shows it, as a test reads it.
type request struct {
	ID          uint64    `json:"id"`
	At          time.Time `json:"at"`
	Address     string    `json:"address"`
	MachineName string    `json:"machine_name"`
	HasMachine  bool      `json:"has_machine"`
	Product     *struct {
		Name   string `json:"name"`
		Family string `json:"family"`
		Known  bool   `json:"known"`
	} `json:"product"`
	Protocol   string     `json:"protocol"`
	Result     string     `json:"result"`
	ClientTime *time.Time `json:"client_time"`
}

type requestPage struct {
	Items []request `json:"items"`
	Total int64     `json:"total"`
}

func results(rs []request) string {
	var out []string
	for _, r := range rs {
		out = append(out, r.Result)
	}
	return strings.Join(out, ",")
}

// seedRequests writes a renewal, an activation from Office, a clock off, a
// knock, and a request for a product Activate does not know.
func seedRequests(s *stack) time.Time {
	now := time.Now().UTC().Truncate(time.Second)
	renewal := windowsAsks("DESKTOP-01", now.Add(-5*time.Minute), 0)
	renewal.LicenseStatus = 1
	unknown := windowsAsks("ODD-PC", now.Add(-time.Minute), 0)
	unknown.SKUID = unknownProduct
	unknown.ApplicationID = officeAsks("", now).ApplicationID
	s.write(
		renewal,
		officeAsks("DESKTOP-01", now.Add(-4*time.Minute)),
		windowsAsks("SKEWED", now.Add(-3*time.Minute), 5*time.Hour),
		knock("10.0.50.12", now.Add(-2*time.Minute)),
		unknown,
	)
	return now
}

func TestRequests(t *testing.T) {
	s := newStack(t)
	seedRequests(s)

	var all requestPage
	s.get("/api/v1/requests", &all)
	if all.Total != 5 || results(all.Items) != "activated,notkms,clock,activated,renewed" {
		t.Fatalf("requests = %d %s", all.Total, results(all.Items))
	}
	odd, knocked := all.Items[0], all.Items[1]
	if odd.Product == nil || odd.Product.Known || odd.Product.Name != unknownProduct.String() || odd.Product.Family != "office" {
		t.Errorf("a product Activate does not know = %+v", odd.Product)
	}
	if knocked.Product != nil || knocked.HasMachine || knocked.MachineName != "" || knocked.Address != "10.0.50.12" || knocked.ClientTime != nil {
		t.Errorf("a knock = %+v", knocked)
	}
	// A list says what a machine's clock said, for the one that was off.
	if skewed := all.Items[2]; skewed.ClientTime == nil || skewed.ClientTime.Sub(skewed.At) != 5*time.Hour {
		t.Errorf("the request with its clock off = %+v", skewed)
	}

	tests := []struct{ query, want string }{
		{"?show=windows", "clock,renewed"},
		{"?show=office", "activated,activated"},
		{"?show=problems", "notkms,clock"},
		{"?q=skewed", "clock"},
		{"?q=10.0.50", "notkms"},
		{"?q=professional%20plus", "activated"},
		{"?limit=2&offset=3", "activated,renewed"},
	}
	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			var got requestPage
			s.get("/api/v1/requests"+tt.query, &got)
			if results(got.Items) != tt.want {
				t.Errorf("= %s, want %s", results(got.Items), tt.want)
			}
		})
	}
}

func TestRequestOpened(t *testing.T) {
	s := newStack(t)
	now := seedRequests(s)
	var all requestPage
	s.get("/api/v1/requests?show=windows", &all)

	var got struct {
		request
		CMID               string `json:"cmid"`
		Application        string `json:"application"`
		Licence            string `json:"licence"`
		ClientsNeeded      uint32 `json:"clients_needed"`
		ClockSkew          int64  `json:"clock_skew"`
		EPID               string `json:"epid"`
		ClientCount        uint32 `json:"client_count"`
		RenewalInterval    uint32 `json:"renewal_interval"`
		ActivationInterval uint32 `json:"activation_interval"`
		HWID               string `json:"hwid"`
		ElapsedMicros      int64  `json:"elapsed_us"`
	}
	s.get(fmt.Sprintf("/api/v1/requests/%d", all.Items[0].ID), &got)
	if got.MachineName != "SKEWED" || got.Result != "clock" || got.ClockSkew != 5*60*60 || got.ClientTime == nil || !got.ClientTime.Equal(now.Add(-3*time.Minute).Add(5*time.Hour)) {
		t.Errorf("SKEWED's request = %+v", got)
	}
	if got.Application != "Windows" || got.Licence != "In grace period" || got.ClientsNeeded != 25 || got.ClientCount != 50 {
		t.Errorf("what it asked and was told = %+v", got)
	}
	if got.RenewalInterval != 10080 || got.ActivationInterval != 120 || got.HWID != "364F463A8863D35F" || got.ElapsedMicros != 3000 || got.EPID == "" || got.CMID == "" {
		t.Errorf("what it was answered = %+v", got)
	}

	refused(t, s.call(http.MethodGet, "/api/v1/requests/999999", nil), http.StatusNotFound, "not_found")
	refused(t, s.call(http.MethodGet, "/api/v1/requests/nope", nil), http.StatusBadRequest, "bad_request")
}

func TestRequestCounts(t *testing.T) {
	s := newStack(t)
	now := seedRequests(s)
	s.write(windowsAsks("OLD-PC", now.AddDate(0, 0, -40), 0))

	var got struct {
		All      int64      `json:"all"`
		Windows  int64      `json:"windows"`
		Office   int64      `json:"office"`
		Problems int64      `json:"problems"`
		Oldest   *time.Time `json:"oldest"`
		KeepDays int        `json:"keep_days"`
	}
	s.get("/api/v1/requests/counts", &got)
	if got.All != 6 || got.Windows != 3 || got.Office != 2 || got.Problems != 2 || got.KeepDays != 90 {
		t.Errorf("counts = %+v", got)
	}
	if got.Oldest == nil || !got.Oldest.Equal(now.AddDate(0, 0, -40)) {
		t.Errorf("oldest = %v", got.Oldest)
	}
}

func TestRequestsCSV(t *testing.T) {
	s := newStack(t)
	seedRequests(s)

	w := s.call(http.MethodGet, "/api/v1/requests.csv?show=problems", nil)
	if w.Code != http.StatusOK || !strings.HasPrefix(w.Header().Get("Content-Disposition"), "attachment; filename=activate-requests-") {
		t.Fatalf("csv = %d %v", w.Code, w.Header())
	}
	rows, err := csv.NewReader(w.Body).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 || rows[1][3] != "notkms" || rows[2][3] != "clock" {
		t.Errorf("rows = %v", rows)
	}
}
