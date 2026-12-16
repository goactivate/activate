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
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestScript(t *testing.T) {
	s := newStack(t)

	w := s.call(http.MethodGet, "/activate.ps1", nil)
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "text/plain; charset=utf-8" || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("script = %d %v", w.Code, w.Header())
	}
	script := w.Body.String()
	for _, want := range []string{
		// Before an address is set, the name the script was fetched by.
		"$kmsHost = 'kms.example'",
		"Write-Host 'Activate at kms.example'",
		"irm http://kms.example:8080/activate.ps1 | iex",
		"'2de67392-b7a7-462a-b1ca-108dd189f588' = @('Windows 10/11 Pro', 'W269N-WFGWX-YVC9B-4J6C9-T83GX')",
		"Done. Each renews every 7 days.",
		// On 1688 the machine is told no port, and forgets one it was told.
		"-MethodName ClearKeyManagementServicePort",
	} {
		if !strings.Contains(script, want) {
			t.Errorf("the script lacks %q", want)
		}
	}
	for _, unwanted := range []string{":1688", "$kmsPort", "SetKeyManagementServicePort"} {
		if strings.Contains(script, unwanted) {
			t.Errorf("the script has %q, on port 1688", unwanted)
		}
	}

	if w := s.call(http.MethodPut, "/api/v1/settings/server", serverForm(func(f map[string]any) {
		f["address"] = "10.0.0.5"
		f["port"] = 1689
		f["renewal_days"] = 3
	})); w.Code != http.StatusOK {
		t.Fatalf("save = %d %s", w.Code, w.Body)
	}
	script = s.call(http.MethodGet, "/activate.ps1", nil).Body.String()
	for _, want := range []string{
		"$kmsHost = '10.0.0.5'",
		"$kmsPort = [uint32]1689",
		"Write-Host 'Activate at 10.0.0.5:1689'",
		"-MethodName SetKeyManagementServicePort -Arguments @{ PortNumber = $kmsPort }",
		"Done. Each renews every 3 days.",
	} {
		if !strings.Contains(script, want) {
			t.Errorf("the script lacks %q", want)
		}
	}
	if strings.Contains(script, "ClearKeyManagementServicePort") {
		t.Error("the script clears the port it was told to set")
	}
}

// Before an address is set, a name that could end the quotes it goes between
// is not put in a script that runs as administrator.
func TestScriptRefusesAHostItCannotQuote(t *testing.T) {
	s := newStack(t)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/activate.ps1", nil)
	req.Host = "kms'; Remove-Item C:\\ -Recurse; '"
	w := httptest.NewRecorder()
	s.engine.ServeHTTP(w, req)
	refused(t, w, http.StatusConflict, "conflict")
}
