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

// Package views is how the records the API shows in more than one place look
// on the wire: a product, a machine with its products, and a request.
//
// Each resource keeps its own request and response types in its handler.go.
// These are the ones several resources share, so that a machine looks the
// same on the overview, in the list and on its own page, and a page has one
// type for it rather than three that drift apart. They are built from the
// models field by field, so a column added to a model is never published by
// accident.
package views

import (
	"fmt"
	"time"

	"github.com/goactivate/activate/models"
	"github.com/goactivate/activate/services/kms"
	"github.com/goactivate/activate/services/machines"
	"github.com/goactivate/activate/services/products"
)

// Product names a product: what a machine activated, or asked to.
type Product struct {
	SKUID string `json:"sku_id"`
	// Name is the product's name, or its SKU ID for one not in the catalog:
	// a machine asking for a product Activate does not know is still
	// answered.
	Name string `json:"name"`
	// Family is windows, server or office.
	Family string `json:"family"`
	// Known is false for a product not in the catalog, which has no page.
	Known bool `json:"known"`
}

// ProductOf names the product with the given SKU ID. One the catalog does not
// know takes its family from the application that asked for it, so that an
// unknown Office product is still drawn as Office.
func ProductOf(catalog *products.Catalog, sku, appID string) Product {
	if p, ok := catalog.LookupString(sku); ok {
		return Product{SKUID: p.SKUID.String(), Name: p.Name, Family: p.Family, Known: true}
	}
	family := products.FamilyWindows
	if appID == kms.AppOffice.String() || appID == kms.AppOffice2010.String() {
		family = products.FamilyOffice
	}
	return Product{SKUID: sku, Name: sku, Family: family}
}

// licence is what a machine reports of its own licence, in words, by the
// number the protocol carries.
var licence = map[uint32]string{
	0: "Unlicensed",
	1: "Licensed",
	2: "In grace period",
	3: "Out-of-tolerance grace",
	4: "Non-genuine grace",
	5: "Notifications",
	6: "Extended grace",
}

// Licence says in words what a machine reported of its licence.
func Licence(status uint32) string {
	if s, ok := licence[status]; ok {
		return s
	}
	return fmt.Sprintf("Status %d", status)
}

// application names the application a request came from.
var application = map[string]string{
	kms.AppWindows.String():    "Windows",
	kms.AppOffice.String():     "Office 2013 and later",
	kms.AppOffice2010.String(): "Office 2010",
}

// Application says in words which application asked: Windows, or which Office.
func Application(appID string) string {
	if s, ok := application[appID]; ok {
		return s
	}
	return appID
}

// MachineProduct is one product a machine has activated.
type MachineProduct struct {
	Product
	Protocol string `json:"protocol"`
	// Licence is what the machine reported of its licence, in words, at its
	// latest request for the product.
	Licence string `json:"licence"`
	// EPID is the host ePID it was given.
	EPID      string    `json:"epid"`
	Requests  int64     `json:"requests"`
	FirstSeen time.Time `json:"first_seen"`
	LastSeen  time.Time `json:"last_seen"`
	// GoodUntil is when the product's activation runs out, if the machine
	// does not ask again before then.
	GoodUntil time.Time `json:"good_until"`
}

// Machine is a machine, with each product it has activated.
type Machine struct {
	ID      uint64 `json:"id"`
	Name    string `json:"name"`
	Address string `json:"address"`
	// CMID is the machine ID Windows keeps for it.
	CMID string `json:"cmid"`
	Note string `json:"note"`
	// State is active, quiet or lapsed (models.State*).
	State string `json:"state"`
	// ClockOff is true when its latest request came with a clock more than
	// four hours from the server's, and ClockSkew says how far, in seconds:
	// negative when the machine's clock is behind.
	ClockOff  bool      `json:"clock_off"`
	ClockSkew int64     `json:"clock_skew"`
	Requests  int64     `json:"requests"`
	FirstSeen time.Time `json:"first_seen"`
	LastSeen  time.Time `json:"last_seen"`
	GoodUntil time.Time `json:"good_until"`
	// Products is never null, so a page can loop over it without a check.
	Products []MachineProduct `json:"products"`
}

// MachineOf shows m, its state as it stands at now.
func MachineOf(catalog *products.Catalog, m models.Machine, now time.Time) Machine {
	out := Machine{
		ID:        m.ID,
		Name:      m.Name,
		Address:   m.Address,
		CMID:      m.CMID,
		Note:      m.Note,
		State:     m.State(now),
		ClockOff:  m.ClockOff,
		ClockSkew: m.ClockSkew,
		Requests:  m.Requests,
		FirstSeen: m.FirstSeen,
		LastSeen:  m.LastSeen,
		GoodUntil: m.GoodUntil(),
		Products:  make([]MachineProduct, 0, len(m.Products)),
	}
	for _, p := range m.Products {
		out.Products = append(out.Products, MachineProduct{
			Product:   ProductOf(catalog, p.SKUID, p.AppID),
			Protocol:  p.Protocol,
			Licence:   Licence(p.LicenseStatus),
			EPID:      p.EPID,
			Requests:  p.Requests,
			FirstSeen: p.FirstSeen,
			LastSeen:  p.LastSeen,
			GoodUntil: p.GoodUntil(),
		})
	}
	return out
}

// Machines shows each of ms.
func Machines(catalog *products.Catalog, ms []models.Machine, now time.Time) []Machine {
	out := make([]Machine, 0, len(ms))
	for _, m := range ms {
		out = append(out, MachineOf(catalog, m, now))
	}
	return out
}

// Request is one request, as a list shows it.
type Request struct {
	ID      uint64    `json:"id"`
	At      time.Time `json:"at"`
	Address string    `json:"address"`
	// MachineName is the name the machine gave. It is empty for a connection
	// that was not a KMS request, which gives none.
	MachineName string `json:"machine_name"`
	// HasMachine is true when the request is a kept machine's, so its name
	// can lead to the machine's page. A request is deleted with its machine,
	// so only a connection that was not KMS has none.
	HasMachine bool `json:"has_machine"`
	// Product is null for a connection that was not a KMS request.
	Product  *Product `json:"product"`
	Protocol string   `json:"protocol"`
	// Result is activated, renewed, clock or notkms (models.Result*).
	Result string `json:"result"`
	// ClientTime is the time the machine's clock said when it asked, which a
	// list shows beside a clock that was off. It is null for a connection
	// that was not a KMS request.
	ClientTime *time.Time `json:"client_time"`
}

// RequestOf shows r as a list does.
func RequestOf(catalog *products.Catalog, r models.Request) Request {
	out := Request{
		ID:          r.ID,
		At:          r.At,
		Address:     r.Address,
		MachineName: r.MachineName,
		HasMachine:  r.MachineID != nil,
		Protocol:    r.Protocol,
		Result:      r.Result(),
		ClientTime:  r.ClientTime,
	}
	if r.Problem != kms.ProblemNotKMS {
		p := ProductOf(catalog, r.SKUID, r.AppID)
		out.Product = &p
	}
	return out
}

// Requests shows each of rs.
func Requests(catalog *products.Catalog, rs []models.Request) []Request {
	out := make([]Request, 0, len(rs))
	for _, r := range rs {
		out = append(out, RequestOf(catalog, r))
	}
	return out
}

// Counts are how many machines there are, by state, as the bar, the overview
// and the list of machines count them.
type Counts struct {
	Machines int64 `json:"machines"`
	Active   int64 `json:"active"`
	Quiet    int64 `json:"quiet"`
	Lapsed   int64 `json:"lapsed"`
	ClockOff int64 `json:"clock_off"`
	// Look is the machines that need a look: quiet, lapsed, or with a clock
	// off. It is the number beside Machines in the bar.
	Look   int64 `json:"look"`
	Office int64 `json:"office"`
	// Products is the products activated, over every machine.
	Products int64 `json:"products"`
	NewWeek  int64 `json:"new_week"`
}

// CountsOf shows c.
func CountsOf(c machines.Counts) Counts {
	return Counts{
		Machines: c.Machines,
		Active:   c.Active,
		Quiet:    c.Quiet,
		Lapsed:   c.Lapsed,
		ClockOff: c.ClockOff,
		Look:     c.Look,
		Office:   c.Office,
		Products: c.Products,
		NewWeek:  c.NewWeek,
	}
}

// RequestCounts are the figures the overview and the activity show about
// requests. Today is the server's today.
type RequestCounts struct {
	All          int64 `json:"all"`
	Windows      int64 `json:"windows"`
	Office       int64 `json:"office"`
	Problems     int64 `json:"problems"`
	Today        int64 `json:"today"`
	TodayWindows int64 `json:"today_windows"`
	TodayOffice  int64 `json:"today_office"`
}

// RequestCountsOf shows c.
func RequestCountsOf(c machines.RequestCounts) RequestCounts {
	return RequestCounts{
		All:          c.All,
		Windows:      c.Windows,
		Office:       c.Office,
		Problems:     c.Problems,
		Today:        c.Today,
		TodayWindows: c.TodayWindows,
		TodayOffice:  c.TodayOffice,
	}
}
