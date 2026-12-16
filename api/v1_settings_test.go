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
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

type settingsBody struct {
	Server struct {
		Address     string `json:"address"`
		Port        int    `json:"port"`
		Domain      string `json:"domain"`
		LCID        int    `json:"lcid"`
		RenewalDays int    `json:"renewal_days"`
		RetryHours  int    `json:"retry_hours"`
		ClientCount int    `json:"client_count"`
	} `json:"server"`
	Identity struct {
		EPIDWindows    string `json:"epid_windows"`
		EPIDOffice     string `json:"epid_office"`
		EPIDOffice2010 string `json:"epid_office2010"`
		HWID           string `json:"hwid"`
	} `json:"identity"`
	Data struct {
		KeepRequestsDays int    `json:"keep_requests_days"`
		ForgetMachines   string `json:"forget_machines"`
	} `json:"data"`
	Choices struct {
		Languages []struct {
			LCID int    `json:"lcid"`
			Name string `json:"name"`
		} `json:"languages"`
		KeepRequests []int    `json:"keep_requests"`
		Forget       []string `json:"forget"`
	} `json:"choices"`
	Environment []struct {
		Name  string `json:"name"`
		Value string `json:"value"`
	} `json:"environment"`
}

func TestSettings(t *testing.T) {
	s := newStack(t)
	var got settingsBody
	s.get("/api/v1/settings", &got)

	if got.Server.Port != 1688 || got.Server.LCID != 1033 || got.Server.RenewalDays != 7 || got.Server.RetryHours != 2 || got.Server.ClientCount != 0 {
		t.Errorf("server = %+v, want Windows' own defaults", got.Server)
	}
	if !strings.Contains(got.Identity.EPIDWindows, "-1033-") || len(got.Identity.HWID) != 16 {
		t.Errorf("identity = %+v", got.Identity)
	}
	if got.Data.KeepRequestsDays != 90 || got.Data.ForgetMachines != "never" {
		t.Errorf("data = %+v", got.Data)
	}
	if len(got.Choices.Languages) == 0 || len(got.Choices.KeepRequests) != 4 || len(got.Choices.Forget) != 3 {
		t.Errorf("choices = %+v", got.Choices)
	}
	env := map[string]string{}
	for _, e := range got.Environment {
		env[e.Name] = e.Value
	}
	if env["KMS_ADDR"] != "127.0.0.1:0" || env["ADDR"] != ":8080" || env["DB_NAME"] != "/data/activate.db" || env["LOG_LEVEL"] != "info" || env["TZ"] != "UTC" {
		t.Errorf("environment = %v", env)
	}
}

func TestSavingServerSettings(t *testing.T) {
	s := newStack(t)
	var before settingsBody
	s.get("/api/v1/settings", &before)

	w := s.call(http.MethodPut, "/api/v1/settings/server", serverForm(func(f map[string]any) {
		f["address"] = "kms.corp.lan"
		f["domain"] = "corp.lan."
		f["lcid"] = 2057
		f["renewal_days"] = 3
	}))
	var got settingsBody
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &got) != nil {
		t.Fatalf("save = %d %s", w.Code, w.Body)
	}
	if got.Server.Address != "kms.corp.lan" || got.Server.Domain != "corp.lan" || got.Server.RenewalDays != 3 || got.Server.LCID != 2057 {
		t.Errorf("saved = %+v", got.Server)
	}
	// A new language is in the ePIDs at once; the rest of them is kept.
	if !strings.Contains(got.Identity.EPIDWindows, "-2057-") || got.Identity.HWID != before.Identity.HWID {
		t.Errorf("identity = %+v, was %+v", got.Identity, before.Identity)
	}

	var st status
	s.get("/api/v1/server", &st)
	if st.Reach.Address != "kms.corp.lan" || st.Reach.Domain != "corp.lan" {
		t.Errorf("the server's reach = %+v", st.Reach)
	}

	// A refusal names the field it is about, so the form can say so there.
	e := refused(t, s.call(http.MethodPut, "/api/v1/settings/server", serverForm(func(f map[string]any) { f["address"] = "http://kms" })), http.StatusUnprocessableEntity, "validation_failed")
	if e.Details["field"] != "address" {
		t.Errorf("refusal = %+v", e)
	}
	refused(t, s.call(http.MethodPut, "/api/v1/settings/server", "not a form"), http.StatusUnprocessableEntity, "validation_failed")
}

func TestSavingDataSettings(t *testing.T) {
	s := newStack(t)
	w := s.call(http.MethodPut, "/api/v1/settings/data", map[string]any{"keep_requests_days": 30, "forget_machines": "lapsed"})
	var got settingsBody
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &got) != nil {
		t.Fatalf("save = %d %s", w.Code, w.Body)
	}
	if got.Data.KeepRequestsDays != 30 || got.Data.ForgetMachines != "lapsed" {
		t.Errorf("saved = %+v", got.Data)
	}
	e := refused(t, s.call(http.MethodPut, "/api/v1/settings/data", map[string]any{"keep_requests_days": 7, "forget_machines": "never"}), http.StatusUnprocessableEntity, "validation_failed")
	if e.Details["field"] != "keep_requests_days" {
		t.Errorf("refusal = %+v", e)
	}
}

func TestNewIdentity(t *testing.T) {
	s := newStack(t)
	var before, after settingsBody
	s.get("/api/v1/settings", &before)
	w := s.call(http.MethodPost, "/api/v1/settings/identity", nil)
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &after) != nil {
		t.Fatalf("new identity = %d %s", w.Code, w.Body)
	}
	if after.Identity.EPIDWindows == before.Identity.EPIDWindows || after.Identity.HWID == before.Identity.HWID {
		t.Errorf("the identity is the same: %+v", after.Identity)
	}
}
