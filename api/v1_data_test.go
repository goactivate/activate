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
	"encoding/json"
	"net/http"
	"strconv"
	"testing"
	"time"
)

func TestData(t *testing.T) {
	s := newStack(t)
	seedMachines(s)

	var got struct {
		Machines int64      `json:"machines"`
		Requests int64      `json:"requests"`
		Oldest   *time.Time `json:"oldest"`
		Bytes    int64      `json:"bytes"`
		File     string     `json:"file"`
	}
	s.get("/api/v1/data", &got)
	if got.Machines != 4 || got.Requests != 5 || got.Bytes <= 0 || got.File != "/data/activate.db" {
		t.Errorf("data = %+v", got)
	}
	// LAPSED-PC's request, 200 days ago, is the oldest kept.
	if got.Oldest == nil || time.Since(*got.Oldest) < 199*24*time.Hour {
		t.Errorf("oldest = %v", got.Oldest)
	}

	// With nothing kept, there is no oldest.
	empty := newStack(t)
	got.Oldest = &time.Time{}
	empty.get("/api/v1/data", &got)
	if got.Oldest != nil || got.Requests != 0 {
		t.Errorf("data with nothing kept = %+v", got)
	}
}

func TestBackup(t *testing.T) {
	s := newStack(t)
	seedMachines(s)

	w := s.call(http.MethodGet, "/api/v1/data/backup", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("backup = %d %s", w.Code, w.Body)
	}
	if got := w.Header().Get("Content-Disposition"); got != "attachment; filename=activate-"+time.Now().UTC().Format(time.DateOnly)+".db" {
		t.Errorf("Content-Disposition = %q", got)
	}
	if got := w.Header().Get("Content-Type"); got != "application/vnd.sqlite3" {
		t.Errorf("Content-Type = %q", got)
	}
	if !bytes.HasPrefix(w.Body.Bytes(), []byte("SQLite format 3\x00")) {
		t.Errorf("the backup is not a SQLite database: %q", w.Body.Bytes()[:min(16, w.Body.Len())])
	}
	if n, err := strconv.Atoi(w.Header().Get("Content-Length")); err != nil || n != w.Body.Len() {
		t.Errorf("Content-Length = %q for %d bytes", w.Header().Get("Content-Length"), w.Body.Len())
	}
}

func TestStartOver(t *testing.T) {
	s := newStack(t)
	seedMachines(s)
	var before settingsBody
	s.get("/api/v1/settings", &before)

	e := refused(t, s.call(http.MethodPost, "/api/v1/data/start-over", map[string]any{"confirm": "yes"}), http.StatusUnprocessableEntity, "validation_failed")
	if e.Details["field"] != "confirm" {
		t.Errorf("refusal = %+v", e)
	}
	refused(t, s.call(http.MethodPost, "/api/v1/data/start-over", map[string]any{}), http.StatusUnprocessableEntity, "validation_failed")

	if w := s.call(http.MethodPost, "/api/v1/data/start-over", map[string]any{"confirm": " Start Over "}); w.Code != http.StatusNoContent {
		t.Fatalf("start over = %d %s", w.Code, w.Body)
	}
	var page machinePage
	s.get("/api/v1/machines", &page)
	var after settingsBody
	s.get("/api/v1/settings", &after)
	if page.Total != 0 || after.Identity != before.Identity {
		t.Errorf("after starting over: %d machines, identity %+v (was %+v)", page.Total, after.Identity, before.Identity)
	}
}

// Every answer of the API is one never to keep, and another site cannot make
// a visitor's browser change anything: here, delete every machine.
func TestTheVersionsTier(t *testing.T) {
	s := newStack(t)
	seedMachines(s)

	w := s.call(http.MethodGet, "/api/v1/machines", nil)
	if got := w.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q", got)
	}

	body, _ := json.Marshal(map[string]any{"confirm": "start over"})
	req, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, "http://kms.example:8080/api/v1/data/start-over", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	req.Header.Set("Origin", "https://evil.example")
	rec := newRecorder()
	s.engine.ServeHTTP(rec, req)
	refused(t, rec, http.StatusForbidden, "forbidden")

	var page machinePage
	s.get("/api/v1/machines", &page)
	if page.Total != 4 {
		t.Errorf("%d machines left after a request from another site", page.Total)
	}
}
