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

package products_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/goactivate/activate/services/productdb"
	"github.com/goactivate/activate/services/products"
)

func catalog(t *testing.T) *products.Catalog {
	t.Helper()
	return products.New(productdb.MustLoad())
}

// Every product a machine can be given a key for is in a family, and carries
// what the products page and the setup commands need.
func TestEveryProductIsComplete(t *testing.T) {
	c := catalog(t)
	for _, family := range []string{products.FamilyWindows, products.FamilyServer, products.FamilyOffice} {
		if c.Count(family) == 0 {
			t.Errorf("no %s products", family)
		}
	}
	for _, p := range c.All() {
		if p.Name == "" || p.Key == "" || p.Group == "" || p.Protocol == "" || p.ClientsNeeded == 0 {
			t.Errorf("incomplete product: %+v", p)
		}
		if p.Protocol != "v4" && p.Protocol != "v5" && p.Protocol != "v6" {
			t.Errorf("%s's protocol = %q, want v4, v5 or v6", p.Name, p.Protocol)
		}
		if lower := strings.ToLower(p.Name); strings.Contains(lower, "preview") || strings.Contains(lower, "insider") {
			t.Errorf("a preview is listed: %s", p.Name)
		}
	}
}

func TestLookup(t *testing.T) {
	c := catalog(t)
	p, ok := c.Lookup(uuid.MustParse("2de67392-b7a7-462a-b1ca-108dd189f588"))
	if !ok || p.Family != products.FamilyWindows || p.Key != "W269N-WFGWX-YVC9B-4J6C9-T83GX" || p.ClientsNeeded != 25 || p.Office() {
		t.Errorf("Windows 10/11 Pro = %+v, %v", p, ok)
	}
	if _, ok := c.LookupString("not a uuid"); ok {
		t.Error("text that is not an id was found")
	}
}

// A SKU newer than the product database is shown by its id, which is what
// anyone would search for.
func TestNameOfAnUnknownProductIsItsID(t *testing.T) {
	const unknown = "00000000-1111-2222-3333-444444444444"
	if got := catalog(t).Name(unknown); got != unknown {
		t.Errorf("Name(%s) = %q", unknown, got)
	}
}

func TestSearchNeedsEveryWord(t *testing.T) {
	c := catalog(t)
	found := c.Search("OFFICE pro plus")
	if len(found) == 0 {
		t.Fatal("no Office Professional Plus found")
	}
	for _, p := range found {
		hay := strings.ToLower(p.Name + " " + p.Group + " " + p.Key)
		for _, w := range []string{"office", "pro", "plus"} {
			if !strings.Contains(hay, w) {
				t.Errorf("%s does not contain %q", p.Name, w)
			}
		}
	}
	if c.Search("   ") != nil {
		t.Error("an empty search matched something")
	}
	if skus := c.SKUsMatching("windows 10/11 pro"); len(skus) == 0 {
		t.Error("SKUsMatching found nothing by name")
	}
}
