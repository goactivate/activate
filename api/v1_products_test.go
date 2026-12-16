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
	"errors"
	"net"
	"net/http"
	"testing"
	"time"
)

type product struct {
	SKUID         string `json:"sku_id"`
	Name          string `json:"name"`
	Family        string `json:"family"`
	Group         string `json:"group"`
	Key           string `json:"key"`
	ClientsNeeded int    `json:"clients_needed"`
	Reported      uint32 `json:"reported"`
	Protocol      string `json:"protocol"`
	Current       bool   `json:"current"`
	Machines      int64  `json:"machines"`
}

func TestProducts(t *testing.T) {
	s := newStack(t)
	now := time.Now().UTC()
	s.write(windowsAsks("DESKTOP-01", now, 0), windowsAsks("DESKTOP-02", now, 0))

	var all struct {
		Items []product `json:"items"`
	}
	s.get("/api/v1/products", &all)
	if len(all.Items) < 100 {
		t.Fatalf("the catalog has %d products", len(all.Items))
	}
	families := map[string]int{}
	var pro product
	for _, p := range all.Items {
		families[p.Family]++
		if p.SKUID == windowsPro.String() {
			pro = p
		}
	}
	if families["windows"] == 0 || families["server"] == 0 || families["office"] == 0 {
		t.Errorf("families = %v", families)
	}
	if pro.Name != "Windows 10/11 Pro" || pro.Key != "W269N-WFGWX-YVC9B-4J6C9-T83GX" || pro.ClientsNeeded != 25 || pro.Reported != 50 || pro.Machines != 2 || !pro.Current || pro.Protocol != "v6" {
		t.Errorf("Windows 10/11 Pro = %+v", pro)
	}

	var found struct {
		Items []product `json:"items"`
	}
	s.get("/api/v1/products?q=W269N", &found)
	if len(found.Items) != 1 || found.Items[0].SKUID != windowsPro.String() {
		t.Errorf("searching by key = %+v", found.Items)
	}

	// A fixed count is what every product is told, within what it accepts.
	if w := s.call(http.MethodPut, "/api/v1/settings/server", serverForm(func(f map[string]any) { f["client_count"] = 30 })); w.Code != http.StatusOK {
		t.Fatalf("save = %d %s", w.Code, w.Body)
	}
	s.get("/api/v1/products?q=W269N", &found)
	if found.Items[0].Reported != 30 {
		t.Errorf("reported = %d, want the 30 set", found.Items[0].Reported)
	}
}

func TestConnectDNS(t *testing.T) {
	s := newStack(t)
	type check struct {
		Domain  string `json:"domain"`
		Name    string `json:"name"`
		Found   bool   `json:"found"`
		Leads   bool   `json:"leads"`
		Problem string `json:"problem"`
		Records []struct {
			Target   string `json:"target"`
			Port     uint16 `json:"port"`
			Activate bool   `json:"activate"`
		} `json:"records"`
	}

	var got check
	s.get("/api/v1/connect/dns", &got)
	if got.Domain != "" || got.Name != "" || got.Found {
		t.Errorf("with no domain set = %+v, want nothing looked up", got)
	}

	if w := s.call(http.MethodPut, "/api/v1/settings/server", serverForm(func(f map[string]any) {
		f["address"] = "kms.corp.lan"
		f["domain"] = "corp.lan"
	})); w.Code != http.StatusOK {
		t.Fatalf("save = %d %s", w.Code, w.Body)
	}
	s.get("/api/v1/connect/dns", &got)
	if got.Domain != "corp.lan" || got.Name != "_vlmcs._tcp.corp.lan" || got.Found || got.Problem != "" {
		t.Errorf("no record = %+v", got)
	}

	s.resolver.name = "corp.lan"
	s.resolver.records = []*net.SRV{{Target: "old-kms.corp.lan.", Port: 1688}, {Target: "kms.corp.lan.", Port: 1688}}
	s.get("/api/v1/connect/dns", &got)
	if !got.Found || !got.Leads || len(got.Records) != 2 || got.Records[0].Activate || !got.Records[1].Activate {
		t.Errorf("a record = %+v", got)
	}

	s.resolver.err = errors.New("i/o timeout")
	s.get("/api/v1/connect/dns", &got)
	if got.Found || got.Problem == "" {
		t.Errorf("a DNS server that does not answer = %+v", got)
	}
}

// serverForm is Settings › Server's form as it stands on a new server, with
// change made to it.
func serverForm(change func(map[string]any)) map[string]any {
	f := map[string]any{
		"address":      "",
		"port":         1688,
		"domain":       "",
		"lcid":         1033,
		"renewal_days": 7,
		"retry_hours":  2,
		"client_count": 0,
	}
	change(f)
	return f
}
