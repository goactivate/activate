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
	"testing"
	"time"
)

func TestOverview(t *testing.T) {
	s := newStack(t)
	now := time.Now().UTC().Truncate(time.Second)
	asked := []time.Time{now.Add(-time.Minute), now.Add(-time.Minute), now.Add(-2 * time.Hour), now.AddDate(0, 0, -20)}
	s.write(
		windowsAsks("DESKTOP-01", asked[0], 0),
		officeAsks("DESKTOP-01", asked[1]),
		windowsAsks("SKEWED", asked[2], -5*time.Hour),
		windowsAsks("QUIET-PC", asked[3], 0),
		knock("10.0.50.12", now.Add(-time.Hour)),
		knock("10.0.50.12", now.Add(-3*time.Hour)),
		knock("10.0.50.99", now.AddDate(0, 0, -10)), // longer ago than "Needs a look" looks
	)

	var got struct {
		Counts struct {
			Machines int64 `json:"machines"`
			ClockOff int64 `json:"clock_off"`
			Quiet    int64 `json:"quiet"`
		} `json:"counts"`
		Requests struct {
			All      int64 `json:"all"`
			Problems int64 `json:"problems"`
			Today    int64 `json:"today"`
		} `json:"requests"`
		Newest *struct {
			Name string `json:"name"`
		} `json:"newest"`
		Days []struct {
			Date    string `json:"date"`
			Windows int    `json:"windows"`
			Office  int    `json:"office"`
		} `json:"days"`
		ClockOff []struct {
			Name      string `json:"name"`
			ClockSkew int64  `json:"clock_skew"`
		} `json:"clock_off"`
		Knocks []struct {
			Address string `json:"address"`
			Times   int64  `json:"times"`
		} `json:"knocks"`
		Latest []struct {
			MachineName string `json:"machine_name"`
			Result      string `json:"result"`
			Product     *struct {
				Name   string `json:"name"`
				Family string `json:"family"`
			} `json:"product"`
		} `json:"latest"`
		InUse []struct {
			Name     string `json:"name"`
			Machines int64  `json:"machines"`
		} `json:"in_use"`
	}
	s.get("/api/v1/overview", &got)

	if got.Counts.Machines != 3 || got.Counts.ClockOff != 1 || got.Counts.Quiet != 1 {
		t.Errorf("counts = %+v", got.Counts)
	}
	// Today is UTC's here, so a request an hour or two ago may be yesterday's.
	midnight := now.Truncate(24 * time.Hour)
	today := 0
	for _, at := range asked {
		if !at.Before(midnight) {
			today++
		}
	}
	if got.Requests.All != 7 || got.Requests.Problems != 4 || got.Requests.Today != int64(today) {
		t.Errorf("requests = %+v, want 7 in all, 4 problems, %d today", got.Requests, today)
	}
	if got.Newest == nil || got.Newest.Name != "DESKTOP-01" {
		t.Errorf("newest = %+v", got.Newest)
	}

	if len(got.Days) != 30 || got.Days[29].Date != now.Format(time.DateOnly) {
		t.Fatalf("days = %d, the last %+v", len(got.Days), got.Days[len(got.Days)-1])
	}
	charted := 0
	for _, d := range got.Days {
		charted += d.Windows + d.Office
	}
	if charted != 4 {
		t.Errorf("the chart holds %d requests, want the 4 KMS ones", charted)
	}

	if len(got.ClockOff) != 1 || got.ClockOff[0].Name != "SKEWED" || got.ClockOff[0].ClockSkew != -5*60*60 {
		t.Errorf("clock off = %+v", got.ClockOff)
	}
	if len(got.Knocks) != 1 || got.Knocks[0].Address != "10.0.50.12" || got.Knocks[0].Times != 2 {
		t.Errorf("knocks = %+v", got.Knocks)
	}
	if len(got.Latest) != 4 || got.Latest[0].MachineName != "DESKTOP-01" || got.Latest[0].Product == nil {
		t.Fatalf("latest = %+v", got.Latest)
	}
	for _, r := range got.Latest {
		if r.Result == "notkms" {
			t.Errorf("a knock is among the latest requests: %+v", r)
		}
	}
	if len(got.InUse) != 2 || got.InUse[0].Name != "Windows 10/11 Pro" || got.InUse[0].Machines != 3 || got.InUse[1].Machines != 1 {
		t.Errorf("in use = %+v", got.InUse)
	}
}

// A new server has nothing to show, and says so with empty lists rather than
// nulls a page would have to check for.
func TestOverviewOfANewServer(t *testing.T) {
	s := newStack(t)
	w := s.call("GET", "/api/v1/overview", nil)
	body := w.Body.String()
	for _, want := range []string{`"newest":null`, `"clock_off":[]`, `"knocks":[]`, `"latest":[]`, `"in_use":[]`} {
		if !contains(body, want) {
			t.Errorf("overview lacks %s: %s", want, body)
		}
	}
}
