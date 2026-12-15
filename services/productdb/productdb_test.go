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

package productdb

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

var (
	appWindows    = uuid.MustParse("55c92734-d682-4d71-983e-d6ec3f16059f")
	appOffice     = uuid.MustParse("0ff1ce15-a989-479d-af46-f275c6370663")
	appOffice2010 = uuid.MustParse("59a52881-a989-479d-af46-f275c6370663")
)

// TestLoad reads the file compiled into the binary, which every check it makes
// when it is read has to pass.
func TestLoad(t *testing.T) {
	db, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	editions := 0
	for _, app := range db.Applications {
		for _, g := range app.Groups {
			editions += len(g.Editions)
		}
	}
	if editions < 100 {
		t.Errorf("the file lists %d editions", editions)
	}
	for _, id := range []uuid.UUID{appWindows, appOffice, appOffice2010} {
		if _, ok := db.Application(id); !ok {
			t.Errorf("application %s is missing", id)
		}
	}
}

// TestLookups follows an edition to its group and application, as a request
// built for it has to.
func TestLookups(t *testing.T) {
	db := MustLoad()

	pro, ok := db.Edition(uuid.MustParse("2de67392-b7a7-462a-b1ca-108dd189f588"))
	if !ok {
		t.Fatal("Windows 10/11 Pro is missing")
	}
	if pro.Name != "Windows 10/11 Pro" || pro.Key != "W269N-WFGWX-YVC9B-4J6C9-T83GX" {
		t.Errorf("edition = %q %q", pro.Name, pro.Key)
	}
	g := pro.Group
	if g.Name != "Windows 10 and 11" || g.Family != FamilyWindows || g.ClientsNeeded != 25 || g.Protocol != 6 || !g.Current {
		t.Errorf("group = %+v", *g)
	}
	if g.Application.ID != appWindows || g.Application.Name != "Windows" {
		t.Errorf("application = %s %q", g.Application.ID, g.Application.Name)
	}
	if got := db.Name(pro.SKU); got != "Windows 10/11 Pro" {
		t.Errorf("Name = %q", got)
	}

	// Something the file does not list is still something to show.
	unknown := uuid.MustParse("11111111-2222-3333-4444-555555555555")
	if got := db.Name(unknown); got != unknown.String() {
		t.Errorf("Name(unknown) = %q, want the id", got)
	}
	if _, ok := db.Edition(unknown); ok {
		t.Error("an unknown edition was found")
	}
	if _, ok := db.Application(unknown); ok {
		t.Error("an unknown application was found")
	}
	if db.HostKey(unknown).Name != db.HostKey(appWindows).Name {
		t.Errorf("an unknown application's host key is %q, want Windows's", db.HostKey(unknown).Name)
	}
}

// TestRealEPIDsFitTheirHostKeys checks the host keys against ePIDs real KMS
// hosts have given out: each one's group, serial and build must be ones its
// application's host key allows, and it must have been activated after both the
// key and the build came out. An ePID Activate makes from the same host key then
// looks like those.
func TestRealEPIDsFitTheirHostKeys(t *testing.T) {
	db := MustLoad()
	for _, tc := range []struct {
		app  uuid.UUID
		epid string
	}{
		{appWindows, "06401-00206-566-174993-03-1033-9600.0000-2802018"},
		{appOffice2010, "06401-00096-208-497764-03-1033-9600.0000-2802018"},
	} {
		key := db.HostKey(tc.app)
		t.Run(key.Name, func(t *testing.T) {
			parts := strings.Split(tc.epid, "-")
			platform, group := atoi(t, parts[0]), atoi(t, parts[1])
			serial := atoi(t, parts[2]+parts[3])
			build := atoi(t, strings.TrimSuffix(parts[6], ".0000"))
			day, year := atoi(t, parts[7][:3]), atoi(t, parts[7][3:])
			activated := time.Date(year, time.January, 1+day, 0, 0, 0, 0, time.UTC)

			if group != key.Group {
				t.Errorf("group = %d, want %d", group, key.Group)
			}
			if serial < key.First || serial > key.Last {
				t.Errorf("serial %d is outside %d to %d", serial, key.First, key.Last)
			}
			if activated.Before(key.Released) {
				t.Errorf("activated %s, before the key came out on %s", activated.Format(time.DateOnly), key.Released.Format(time.DateOnly))
			}
			found := false
			for _, b := range key.Builds {
				if b.Number == build && b.Platform == platform {
					found = true
					if activated.Before(b.Released) {
						t.Errorf("activated %s, before build %d came out", activated.Format(time.DateOnly), build)
					}
				}
			}
			if !found {
				t.Errorf("build %d on platform %d is not one the key installs on", build, platform)
			}
		})
	}
}

func atoi(t *testing.T, s string) int {
	t.Helper()
	n, err := strconv.Atoi(s)
	if err != nil {
		t.Fatalf("%q is not a number", s)
	}
	return n
}

// TestFamiliesComeInOrder checks that the families come in the order the
// products page shows them, which it takes from the file: Windows, then
// Windows Server, then Office.
func TestFamiliesComeInOrder(t *testing.T) {
	order := map[string]int{FamilyWindows: 0, FamilyServer: 1, FamilyOffice: 2}
	last := 0
	for _, app := range MustLoad().Applications {
		for _, g := range app.Groups {
			if order[g.Family] < last {
				t.Errorf("%s (%s) comes after a later family", g.Name, g.Family)
			}
			last = order[g.Family]
		}
	}
}

// valid is the smallest product file that is right in every way, for the cases
// below to break one thing at a time.
const valid = `{
  "builds": [
    { "number": 17763, "platform": 3612, "released": "2018-10-02", "name": "Windows Server 2019" }
  ],
  "applications": [
    {
      "id": "55c92734-d682-4d71-983e-d6ec3f16059f",
      "name": "Windows",
      "host_key": { "name": "Windows Server 2019", "group": 206, "serials": [551000000, 570999999], "released": "2018-10-02", "builds": [17763] },
      "groups": [
        {
          "id": "58e2134f-8e11-4d17-9cb2-91069c151148",
          "name": "Windows 10 and 11",
          "family": "windows",
          "clients_needed": 25,
          "protocol": 6,
          "current": true,
          "editions": [
            { "sku": "2de67392-b7a7-462a-b1ca-108dd189f588", "key": "W269N-WFGWX-YVC9B-4J6C9-T83GX", "name": "Windows 10/11 Pro" },
            { "sku": "a80b5abf-76ad-428b-b05d-a47d2dffeebf", "key": "MH37W-N47XK-V7XM9-C7227-GCQG9", "name": "Windows 10/11 Pro N" }
          ]
        }
      ]
    }
  ]
}`

// TestParseRefusesAMistake breaks the file in each way the reader checks for,
// and expects to be told where.
func TestParseRefusesAMistake(t *testing.T) {
	if _, err := parse([]byte(valid)); err != nil {
		t.Fatalf("the valid file is refused: %v", err)
	}

	for _, tc := range []struct {
		name     string
		old, new string
		want     string
	}{
		{"a field the code does not know", `"current": true`, `"newest": true`, `unknown field "newest"`},
		{"not JSON", `"builds": [`, `"builds": [,`, "products.json:"},
		{"more after the list", "]\n}", "]\n}\n{}", "more after the list"},
		{"a build with no platform", `"platform": 3612`, `"platform": 0`, "build 17763"},
		{"a build released on no date", `"released": "2018-10-02", "name"`, `"released": "2 October 2018", "name"`, `"2 October 2018" is not a date`},
		{"an id written another way", `"id": "55c92734-d682-4d71-983e-d6ec3f16059f"`, `"id": "{55C92734-D682-4D71-983E-D6EC3F16059F}"`, `application "Windows" needs an id`},
		{"a host key with no group", `"group": 206`, `"group": 0`, "host key: it needs a name and a group"},
		{"a host key whose group an ePID cannot hold", `"group": 206`, `"group": 100000`, "a group of up to five digits"},
		{"serials the wrong way round", `[551000000, 570999999]`, `[570999999, 551000000]`, "serials are the first and the last"},
		{"one serial", `[551000000, 570999999]`, `[551000000]`, "serials are the first and the last"},
		{"a host key on no build", `"builds": [17763] }`, `"builds": [] }`, "it lists no builds"},
		{"a host key on a build not listed", `"builds": [17763] }`, `"builds": [9600] }`, "build 9600 is not among the builds"},
		{"a host key released on no date", `"released": "2018-10-02", "builds"`, `"released": "", "builds"`, `host key: released "" is not a date`},
		{"a group with no name", `"name": "Windows 10 and 11"`, `"name": ""`, `group "" needs an id and a name`},
		{"a family there is not", `"family": "windows"`, `"family": "linux"`, `the family "linux" is not windows, server or office`},
		{"a group that needs no clients", `"clients_needed": 25`, `"clients_needed": 0`, "needs the number of clients"},
		{"a protocol there is not", `"protocol": 6`, `"protocol": 7`, "protocol 7 is not 4, 5 or 6"},
		{"an edition that is not a key", `"key": "W269N-WFGWX-YVC9B-4J6C9-T83GX"`, `"key": "W269N-WFGWX"`, `"W269N-WFGWX" is not a product key`},
		{"an edition with no SKU id", `"sku": "2de67392-b7a7-462a-b1ca-108dd189f588"`, `"sku": ""`, `edition "Windows 10/11 Pro" needs a SKU id`},
		{"a SKU id given twice", `"sku": "a80b5abf-76ad-428b-b05d-a47d2dffeebf"`, `"sku": "2de67392-b7a7-462a-b1ca-108dd189f588"`, "is given to both"},
		{"a key given twice", `"key": "MH37W-N47XK-V7XM9-C7227-GCQG9"`, `"key": "W269N-WFGWX-YVC9B-4J6C9-T83GX"`, "W269N-WFGWX-YVC9B-4J6C9-T83GX is given to both"},
		{"a group id that is the application's", `"id": "58e2134f-8e11-4d17-9cb2-91069c151148"`, `"id": "55c92734-d682-4d71-983e-d6ec3f16059f"`, "is given to both"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if !strings.Contains(valid, tc.old) {
				t.Fatalf("the valid file has no %q to change", tc.old)
			}
			_, err := parse([]byte(strings.Replace(valid, tc.old, tc.new, 1)))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %v, want one saying %q", err, tc.want)
			}
		})
	}
}

// TestParseRefusesAnEmptyPart covers the parts of a file that can be left
// empty, which a replacement in the valid file cannot reach.
func TestParseRefusesAnEmptyPart(t *testing.T) {
	for _, tc := range []struct {
		name, file, want string
	}{
		{"no applications", `{"builds": [], "applications": []}`, "there are no applications"},
		{"a build listed twice", `{"builds": [
			{"number": 1, "platform": 1, "released": "2000-01-01", "name": "a"},
			{"number": 1, "platform": 1, "released": "2000-01-01", "name": "a"}]}`, "build 1 is listed twice"},
		{"an application with no groups", `{"builds": [{"number": 1, "platform": 1, "released": "2000-01-01", "name": "a"}],
			"applications": [{"id": "55c92734-d682-4d71-983e-d6ec3f16059f", "name": "Windows",
			"host_key": {"name": "k", "group": 1, "serials": [1, 2], "released": "2000-01-01", "builds": [1]}, "groups": []}]}`,
			`application "Windows" has no groups`},
		{"a group with no editions", `{"builds": [{"number": 1, "platform": 1, "released": "2000-01-01", "name": "a"}],
			"applications": [{"id": "55c92734-d682-4d71-983e-d6ec3f16059f", "name": "Windows",
			"host_key": {"name": "k", "group": 1, "serials": [1, 2], "released": "2000-01-01", "builds": [1]},
			"groups": [{"id": "58e2134f-8e11-4d17-9cb2-91069c151148", "name": "g", "family": "windows",
			"clients_needed": 25, "protocol": 6, "editions": []}]}]}`, `group "g" has no editions`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parse([]byte(tc.file))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %v, want one saying %q", err, tc.want)
			}
		})
	}
}
