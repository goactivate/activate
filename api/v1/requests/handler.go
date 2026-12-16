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

// Package requests is the activity: every request the KMS port has had, what
// each asked and what it was answered, and a CSV of them.
package requests

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/goactivate/activate/api/v1/views"
	"github.com/goactivate/activate/middlewares/response"
	"github.com/goactivate/activate/services/machines"
	"github.com/goactivate/activate/services/products"
	"github.com/goactivate/activate/services/settings"
)

// Handler serves the requests' paths.
type Handler struct {
	machines *machines.Service
	settings *settings.Service
	catalog  *products.Catalog
	// loc is the zone the server keeps its calendar in: what today is, and
	// the date in the name of a CSV.
	loc *time.Location
}

// NewHandler returns the handler.
func NewHandler(machinesService *machines.Service, settingsService *settings.Service, catalog *products.Catalog, loc *time.Location) *Handler {
	return &Handler{machines: machinesService, settings: settingsService, catalog: catalog, loc: loc}
}

// requestResponse is one request, opened: what the machine asked, and what
// Activate answered. A connection that was not a KMS request asked nothing and
// was answered nothing, so all but its time and address are empty.
type requestResponse struct {
	views.Request

	// What it asked.
	CMID        string `json:"cmid"`
	Application string `json:"application"`
	// Licence is what the machine reported of its own licence, in words.
	Licence       string `json:"licence"`
	ClientsNeeded uint32 `json:"clients_needed"`
	// ClockSkew is how far its clock was from the server's, in seconds:
	// negative when it was behind.
	ClockSkew int64 `json:"clock_skew"`

	// What Activate answered.
	EPID        string `json:"epid"`
	ClientCount uint32 `json:"client_count"`
	// RenewalInterval and ActivationInterval are what the machine was told,
	// in minutes: when to renew, and when to try again if it is not yet
	// activated.
	RenewalInterval    uint32 `json:"renewal_interval"`
	ActivationInterval uint32 `json:"activation_interval"`
	HWID               string `json:"hwid"`
	// ElapsedMicros is how long the answer took to make.
	ElapsedMicros int64 `json:"elapsed_us"`
}

// countsResponse is what the activity counts: the requests by kind, when the
// oldest kept came, and how long requests are kept.
type countsResponse struct {
	views.RequestCounts
	// Oldest is null when no request is kept.
	Oldest   *time.Time `json:"oldest"`
	KeepDays int        `json:"keep_days"`
}

// filter reads what the list is narrowed by. A show it does not know is every
// request, as everywhere in the API.
func filter(c *gin.Context) machines.RequestFilter {
	limit, offset := response.PageParams(c)
	return machines.RequestFilter{
		Show:   c.Query("show"),
		Search: c.Query("q"),
		Limit:  limit,
		Offset: offset,
	}
}
