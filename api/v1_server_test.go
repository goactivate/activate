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
	"context"
	"encoding/json"
	"net"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"
)

// status is GET /api/v1/server, as a test reads it.
type status struct {
	Answering   bool       `json:"answering"`
	Listen      string     `json:"listen"`
	Port        int        `json:"port"`
	Problem     string     `json:"problem"`
	PortTaken   bool       `json:"port_taken"`
	Version     string     `json:"version"`
	TimeZone    string     `json:"time_zone"`
	LastRequest *time.Time `json:"last_request"`
	Reach       struct {
		Address string `json:"address"`
		Port    int    `json:"port"`
		Domain  string `json:"domain"`
	} `json:"reach"`
	Counts struct {
		Machines int64 `json:"machines"`
		Active   int64 `json:"active"`
		Quiet    int64 `json:"quiet"`
		ClockOff int64 `json:"clock_off"`
		Look     int64 `json:"look"`
		Office   int64 `json:"office"`
		Products int64 `json:"products"`
	} `json:"counts"`
}

func TestServer(t *testing.T) {
	s := newStack(t)
	now := time.Now().UTC().Truncate(time.Second)
	s.write(
		windowsAsks("DESKTOP-01", now.Add(-time.Hour), 0),
		officeAsks("DESKTOP-01", now.Add(-time.Hour)),
		windowsAsks("OLD-PC", now.AddDate(0, 0, -20), 0),
	)

	var got status
	s.get("/api/v1/server", &got)
	if !got.Answering || got.Problem != "" || got.PortTaken || got.Port != s.kms.Status().Port() || got.Listen != s.kms.Status().Addr {
		t.Errorf("not answering as the port is: %+v", got)
	}
	if got.Version != "1.2.3" || got.TimeZone != "UTC" {
		t.Errorf("version %q, time zone %q", got.Version, got.TimeZone)
	}
	if got.LastRequest == nil || !got.LastRequest.Equal(now.Add(-time.Hour)) {
		t.Errorf("last request = %v, want %v", got.LastRequest, now.Add(-time.Hour))
	}
	if got.Reach.Address != "" || got.Reach.Port != 1688 {
		t.Errorf("reach = %+v, want no address yet, and port 1688", got.Reach)
	}
	c := got.Counts
	if c.Machines != 2 || c.Active != 1 || c.Quiet != 1 || c.Look != 1 || c.Office != 1 || c.Products != 3 {
		t.Errorf("counts = %+v", c)
	}
}

// A port another program holds is said so, in words, and taken as soon as
// it is asked to try again once the port is free.
func TestServerNotAnsweringAndTryingAgain(t *testing.T) {
	var lc net.ListenConfig
	holder, err := lc.Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := newStackOn(t, holder.Addr().String())

	var got status
	s.get("/api/v1/server", &got)
	if got.Answering || !got.PortTaken || !strings.HasPrefix(got.Problem, "Another program is using port ") {
		t.Fatalf("status = %+v, want not answering, with why", got)
	}
	refused(t, s.call(http.MethodPost, "/api/v1/server/self-test", nil), http.StatusServiceUnavailable, "unavailable")

	if err := holder.Close(); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for !got.Answering {
		if time.Now().After(deadline) {
			t.Fatalf("still not answering once the port was free: %+v", got)
		}
		w := s.call(http.MethodPost, "/api/v1/server/retry", nil)
		if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &got) != nil {
			t.Fatalf("retry = %d %s", w.Code, w.Body)
		}
	}
}

// The test runs a real exchange in each version against the KMS port, checks
// every answer, and is not recorded.
func TestSelfTest(t *testing.T) {
	s := newStack(t)
	w := s.call(http.MethodPost, "/api/v1/server/self-test", nil)
	var got struct {
		Items []struct {
			Protocol string `json:"protocol"`
			Product  string `json:"product"`
			Passed   bool   `json:"passed"`
			Checked  string `json:"checked"`
			Problem  string `json:"problem"`
			Count    uint32 `json:"count"`
			EPID     string `json:"epid"`
			HWID     string `json:"hwid"`
		} `json:"items"`
	}
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &got) != nil {
		t.Fatalf("self-test = %d %s", w.Code, w.Body)
	}
	want := []struct {
		protocol, product string
		count             uint32
	}{
		{"v6", "Windows 10/11 Pro", 50},
		{"v5", "Office Professional Plus 2013", 10},
		{"v4", "Windows 7 Enterprise", 50},
	}
	if len(got.Items) != len(want) {
		t.Fatalf("results = %+v", got.Items)
	}
	for i, r := range got.Items {
		if r.Protocol != want[i].protocol || r.Product != want[i].product || !r.Passed || r.Problem != "" || r.Checked == "" || r.Count != want[i].count || r.EPID == "" {
			t.Errorf("result %d = %+v, want %+v passed", i, r, want[i])
		}
	}
	if hwid := got.Items[0].HWID; !regexp.MustCompile(`^[0-9A-F]{16}$`).MatchString(hwid) {
		t.Errorf("v6 HWID = %q", hwid)
	}

	size, err := s.machines.Measure(context.Background())
	if err != nil || size.Machines != 0 || size.Requests != 0 {
		t.Errorf("the test was recorded: %+v, %v", size, err)
	}
}
