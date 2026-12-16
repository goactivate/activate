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
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"
)

// machine is a machine as the API shows it, as a test reads it.
type machine struct {
	ID        uint64    `json:"id"`
	Name      string    `json:"name"`
	Address   string    `json:"address"`
	Note      string    `json:"note"`
	State     string    `json:"state"`
	ClockOff  bool      `json:"clock_off"`
	ClockSkew int64     `json:"clock_skew"`
	Requests  int64     `json:"requests"`
	LastSeen  time.Time `json:"last_seen"`
	GoodUntil time.Time `json:"good_until"`
	Products  []struct {
		SKUID     string    `json:"sku_id"`
		Name      string    `json:"name"`
		Family    string    `json:"family"`
		Known     bool      `json:"known"`
		Protocol  string    `json:"protocol"`
		Licence   string    `json:"licence"`
		EPID      string    `json:"epid"`
		Requests  int64     `json:"requests"`
		GoodUntil time.Time `json:"good_until"`
	} `json:"products"`
}

type machinePage struct {
	Items  []machine `json:"items"`
	Total  int64     `json:"total"`
	Limit  int       `json:"limit"`
	Offset int       `json:"offset"`
}

func names(ms []machine) string {
	var out []string
	for _, m := range ms {
		out = append(out, m.Name)
	}
	return strings.Join(out, ",")
}

// seedMachines writes four machines: one with Windows and Office, one whose
// clock is off, one gone quiet, and one lapsed.
func seedMachines(s *stack) time.Time {
	now := time.Now().UTC().Truncate(time.Second)
	s.write(
		windowsAsks("DESKTOP-01", now.Add(-time.Minute), 0),
		officeAsks("DESKTOP-01", now.Add(-time.Minute)),
		windowsAsks("SKEWED", now.Add(-time.Hour), -5*time.Hour),
		windowsAsks("QUIET-PC", now.AddDate(0, 0, -20), 0),
		windowsAsks("LAPSED-PC", now.AddDate(0, 0, -200), 0),
	)
	return now
}

func TestMachines(t *testing.T) {
	s := newStack(t)
	now := seedMachines(s)

	var all machinePage
	s.get("/api/v1/machines?limit=15", &all)
	if all.Total != 4 || all.Limit != 15 || names(all.Items) != "DESKTOP-01,SKEWED,QUIET-PC,LAPSED-PC" {
		t.Fatalf("machines = %d %s", all.Total, names(all.Items))
	}
	d := all.Items[0]
	if d.State != "active" || len(d.Products) != 2 || d.Products[0].Name != "Windows 10/11 Pro" || d.Products[1].Family != "office" {
		t.Errorf("DESKTOP-01 = %+v", d)
	}
	if !d.GoodUntil.Equal(now.Add(-time.Minute).Add(180*24*time.Hour)) || d.Products[0].Licence != "In grace period" || !d.Products[0].Known {
		t.Errorf("DESKTOP-01 = %+v", d)
	}
	if states := []string{all.Items[1].State, all.Items[2].State, all.Items[3].State}; strings.Join(states, ",") != "active,quiet,lapsed" {
		t.Errorf("states = %v", states)
	}
	if !all.Items[1].ClockOff || all.Items[1].ClockSkew != -5*60*60 {
		t.Errorf("SKEWED = %+v", all.Items[1])
	}

	tests := []struct {
		query string
		want  string
	}{
		{"?show=office", "DESKTOP-01"},
		{"?show=look", "SKEWED,QUIET-PC,LAPSED-PC"},
		{"?q=desk", "DESKTOP-01"},
		{"?product=" + officeProPlus.String(), "DESKTOP-01"},
		{"?sort=name", "DESKTOP-01,LAPSED-PC,QUIET-PC,SKEWED"},
		{"?sort=oldest&limit=2&offset=1", "QUIET-PC,SKEWED"},
		{"?show=nonsense&sort=nonsense", "DESKTOP-01,SKEWED,QUIET-PC,LAPSED-PC"},
	}
	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			var got machinePage
			s.get("/api/v1/machines"+tt.query, &got)
			if names(got.Items) != tt.want {
				t.Errorf("= %s, want %s", names(got.Items), tt.want)
			}
		})
	}
}

func TestMachine(t *testing.T) {
	s := newStack(t)
	seedMachines(s)

	var got struct {
		machine
		History []struct {
			MachineName string `json:"machine_name"`
			HasMachine  bool   `json:"has_machine"`
			Result      string `json:"result"`
		} `json:"history"`
	}
	// A machine is found by its name in any case, as Windows matches names.
	s.get("/api/v1/machines/desktop-01", &got)
	if got.Name != "DESKTOP-01" || got.Requests != 2 || len(got.Products) != 2 {
		t.Fatalf("machine = %+v", got.machine)
	}
	if len(got.History) != 2 || !got.History[0].HasMachine || got.History[0].Result != "activated" {
		t.Errorf("history = %+v", got.History)
	}
	// One whose requests are older than its page lists still has its page.
	s.get("/api/v1/machines/LAPSED-PC", &got)
	if got.Name != "LAPSED-PC" || len(got.History) != 0 {
		t.Errorf("LAPSED-PC = %+v, history %+v", got.machine, got.History)
	}

	refused(t, s.call(http.MethodGet, "/api/v1/machines/NOBODY", nil), http.StatusNotFound, "not_found")
}

func TestMachineNote(t *testing.T) {
	s := newStack(t)
	seedMachines(s)

	if w := s.call(http.MethodPut, "/api/v1/machines/DESKTOP-01/note", map[string]any{"note": "  Reception, front desk  "}); w.Code != http.StatusNoContent {
		t.Fatalf("note = %d %s", w.Code, w.Body)
	}
	var got machine
	s.get("/api/v1/machines/DESKTOP-01", &got)
	if got.Note != "Reception, front desk" {
		t.Errorf("note = %q", got.Note)
	}

	if w := s.call(http.MethodPut, "/api/v1/machines/DESKTOP-01/note", map[string]any{"note": ""}); w.Code != http.StatusNoContent {
		t.Fatalf("clearing = %d %s", w.Code, w.Body)
	}
	s.get("/api/v1/machines/DESKTOP-01", &got)
	if got.Note != "" {
		t.Errorf("note = %q after clearing", got.Note)
	}

	refused(t, s.call(http.MethodPut, "/api/v1/machines/DESKTOP-01/note", map[string]any{}), http.StatusUnprocessableEntity, "validation_failed")
	refused(t, s.call(http.MethodPut, "/api/v1/machines/DESKTOP-01/note", map[string]any{"note": strings.Repeat("x", 501)}), http.StatusUnprocessableEntity, "validation_failed")
	refused(t, s.call(http.MethodPut, "/api/v1/machines/NOBODY/note", map[string]any{"note": "x"}), http.StatusNotFound, "not_found")
}

func TestForgettingMachines(t *testing.T) {
	s := newStack(t)
	seedMachines(s)
	var all machinePage
	s.get("/api/v1/machines?sort=name", &all)
	ids := map[string]uint64{}
	for _, m := range all.Items {
		ids[m.Name] = m.ID
	}

	if w := s.call(http.MethodDelete, "/api/v1/machines/skewed", nil); w.Code != http.StatusNoContent {
		t.Fatalf("forget one = %d %s", w.Code, w.Body)
	}
	refused(t, s.call(http.MethodDelete, "/api/v1/machines/SKEWED", nil), http.StatusNotFound, "not_found")

	// One forgotten by another browser meanwhile is passed over.
	w := s.call(http.MethodPost, "/api/v1/machines/forget", map[string]any{"ids": []uint64{ids["QUIET-PC"], ids["LAPSED-PC"], ids["SKEWED"]}})
	var forgot struct {
		Forgotten int64 `json:"forgotten"`
	}
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &forgot) != nil || forgot.Forgotten != 2 {
		t.Fatalf("forget = %d %s", w.Code, w.Body)
	}
	s.get("/api/v1/machines", &all)
	if names(all.Items) != "DESKTOP-01" {
		t.Errorf("left = %s", names(all.Items))
	}

	for _, body := range []map[string]any{{}, {"ids": []uint64{}}, {"ids": []uint64{0}}} {
		refused(t, s.call(http.MethodPost, "/api/v1/machines/forget", body), http.StatusUnprocessableEntity, "validation_failed")
	}
}

func TestMachinesCSV(t *testing.T) {
	s := newStack(t)
	seedMachines(s)

	w := s.call(http.MethodGet, "/api/v1/machines.csv?show=office", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("csv = %d %s", w.Code, w.Body)
	}
	if got := w.Header().Get("Content-Disposition"); got != `attachment; filename=activate-machines-`+time.Now().UTC().Format(time.DateOnly)+`.csv` {
		t.Errorf("Content-Disposition = %q", got)
	}
	rows, err := csv.NewReader(w.Body).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	// The heading, and a row for each of DESKTOP-01's two products: the
	// list's filter applies, and its paging does not.
	if len(rows) != 3 || rows[1][0] != "DESKTOP-01" || rows[2][0] != "DESKTOP-01" {
		t.Errorf("rows = %v", rows)
	}
}
