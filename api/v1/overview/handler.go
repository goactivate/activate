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

// Package overview is what the overview shows besides the server's state: the
// figures, the requests a day, what needs a look, the latest requests and the
// products in use.
package overview

import (
	"time"

	"github.com/goactivate/activate/api/v1/views"
	"github.com/goactivate/activate/services/machines"
	"github.com/goactivate/activate/services/products"
)

// What the overview shows, and over how long.
const (
	// chartDays is the days the chart of requests covers, today included.
	chartDays = 30
	// knockDays is how far back "Needs a look" looks for what knocked on the
	// port without speaking KMS. A scanner seen once a month ago is not
	// something that needs a look now.
	knockDays = 7
	// latest is how many of the latest requests are listed.
	latest = 7
	// inUse is how many of the products in use are listed.
	inUse = 8
	// clockOff is how many machines with a clock off are named; the rest are
	// counted.
	clockOff = 5
)

// Handler serves the overview.
type Handler struct {
	machines *machines.Service
	catalog  *products.Catalog
	// loc is the zone the server keeps its calendar in: what "today" and the
	// chart's days are.
	loc *time.Location
}

// NewHandler returns the handler, counting days as loc does.
func NewHandler(machinesService *machines.Service, catalog *products.Catalog, loc *time.Location) *Handler {
	return &Handler{machines: machinesService, catalog: catalog, loc: loc}
}

// overviewResponse is the overview.
type overviewResponse struct {
	Counts   views.Counts        `json:"counts"`
	Requests views.RequestCounts `json:"requests"`
	// Newest is the machine first seen most recently, for the figure of
	// machines new this week. Null before the first.
	Newest *newest `json:"newest"`
	// Days are the requests of each of the last 30 days, oldest first.
	Days []day `json:"days"`
	// ClockOff names the machines whose clock is furthest off, and
	// Counts.ClockOff says how many there are in all.
	ClockOff []clockMachine `json:"clock_off"`
	// Knocks are the addresses that knocked on the port in the last week
	// without speaking KMS, most often first.
	Knocks []knock         `json:"knocks"`
	Latest []views.Request `json:"latest"`
	InUse  []productInUse  `json:"in_use"`
}

type newest struct {
	Name      string    `json:"name"`
	FirstSeen time.Time `json:"first_seen"`
}

// day is one day of the chart. Date is the day as the server's calendar has
// it, as text, so that a browser in another zone draws the same days.
type day struct {
	Date    string `json:"date"`
	Windows int    `json:"windows"`
	Office  int    `json:"office"`
}

type clockMachine struct {
	Name string `json:"name"`
	// ClockSkew is how far off its clock was, in seconds: negative when it
	// was behind.
	ClockSkew int64     `json:"clock_skew"`
	LastSeen  time.Time `json:"last_seen"`
}

type knock struct {
	Address string    `json:"address"`
	Times   int64     `json:"times"`
	First   time.Time `json:"first"`
	Last    time.Time `json:"last"`
}

type productInUse struct {
	views.Product
	Machines int64 `json:"machines"`
}
