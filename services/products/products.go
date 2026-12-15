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

// Package products is the list of products Activate answers for, as people
// look for them: by family, newest first, with their public client keys.
//
// It is built once from the product file, which already names everything the
// way an administrator would, says which versions a network is still likely to
// run and lists it all in order. What this package adds is one flat list, to
// page through, search and look products up in.
package products

import (
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/goactivate/activate/services/productdb"
)

// Families, as the products page divides them.
const (
	FamilyWindows = productdb.FamilyWindows
	FamilyServer  = productdb.FamilyServer
	FamilyOffice  = productdb.FamilyOffice
)

// Product is one edition a machine can be activated as.
type Product struct {
	SKUID   uuid.UUID
	Name    string
	Family  string
	Group   string // the activation group, as people say it
	GroupID uuid.UUID
	Key     string // the public KMS client key (GVLK)

	// ClientsNeeded is how many machines a real KMS host must have counted
	// before it activates this product.
	ClientsNeeded int
	// Protocol is the version of the protocol a machine asks for it in,
	// named as a request's is ("v6").
	Protocol string

	// Current is false for a version old enough to fold away.
	Current bool
}

// Office reports whether the product is Office, for the colour it is drawn in.
func (p Product) Office() bool { return p.Family == FamilyOffice }

// Catalog is every product, in the order the products page lists them.
type Catalog struct {
	all   []Product
	bySKU map[uuid.UUID]*Product
}

// New builds the catalog from the product file, keeping the file's order.
func New(db *productdb.DB) *Catalog {
	var all []Product
	for _, app := range db.Applications {
		for _, g := range app.Groups {
			for _, e := range g.Editions {
				all = append(all, Product{
					SKUID:         e.SKU,
					Name:          e.Name,
					Family:        g.Family,
					Group:         g.Name,
					GroupID:       g.ID,
					Key:           e.Key,
					ClientsNeeded: g.ClientsNeeded,
					Protocol:      fmt.Sprintf("v%d", g.Protocol),
					Current:       g.Current,
				})
			}
		}
	}

	c := &Catalog{all: all, bySKU: make(map[uuid.UUID]*Product, len(all))}
	for i := range c.all {
		c.bySKU[c.all[i].SKUID] = &c.all[i]
	}
	return c
}

// All returns every product, in order.
func (c *Catalog) All() []Product { return c.all }

// Family returns the products of one family, in order.
func (c *Catalog) Family(family string) []Product {
	var out []Product
	for _, p := range c.all {
		if p.Family == family {
			out = append(out, p)
		}
	}
	return out
}

// Count returns how many products a family has.
func (c *Catalog) Count(family string) int {
	n := 0
	for _, p := range c.all {
		if p.Family == family {
			n++
		}
	}
	return n
}

// Lookup returns the product with the given SKU id.
func (c *Catalog) Lookup(sku uuid.UUID) (Product, bool) {
	p, ok := c.bySKU[sku]
	if !ok {
		return Product{}, false
	}
	return *p, true
}

// LookupString is Lookup for an id kept as text.
func (c *Catalog) LookupString(sku string) (Product, bool) {
	id, err := uuid.Parse(sku)
	if err != nil {
		return Product{}, false
	}
	return c.Lookup(id)
}

// Name returns a product's name or, for an id the catalog does not know, the id
// itself. That is most often a SKU newer than the product database, and its id
// is what anyone would search for to find out what it is.
func (c *Catalog) Name(sku string) string {
	if p, ok := c.LookupString(sku); ok {
		return p.Name
	}
	return sku
}

// Search returns the products whose name, group or key contains every word of
// the query, ignoring case.
func (c *Catalog) Search(query string) []Product {
	words := strings.Fields(strings.ToLower(query))
	if len(words) == 0 {
		return nil
	}
	var out []Product
	for _, p := range c.all {
		hay := strings.ToLower(p.Name + " " + p.Group + " " + p.Key)
		match := true
		for _, w := range words {
			if !strings.Contains(hay, w) {
				match = false
				break
			}
		}
		if match {
			out = append(out, p)
		}
	}
	return out
}

// SKUsMatching returns the SKU ids of the products whose name contains the
// text, ignoring case, for searching what machines have asked for by name.
func (c *Catalog) SKUsMatching(text string) []string {
	text = strings.ToLower(strings.TrimSpace(text))
	if text == "" {
		return nil
	}
	var out []string
	for _, p := range c.all {
		if strings.Contains(strings.ToLower(p.Name), text) {
			out = append(out, p.SKUID.String())
		}
	}
	return out
}
