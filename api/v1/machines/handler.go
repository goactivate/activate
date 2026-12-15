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

// Package machines is the machines: the list, a CSV of it, each machine's own
// page and its note, and forgetting them.
package machines

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/goactivate/activate/api/v1/views"
	"github.com/goactivate/activate/middlewares/response"
	"github.com/goactivate/activate/services/machines"
	"github.com/goactivate/activate/services/products"
)

// historyDays is how far back a machine's page lists its requests, and
// historyMost how many it lists at most. A machine renews each product every
// week, so a month is a handful of requests; the most is for one that has been
// retrying every two hours.
const (
	historyDays = 30
	historyMost = 50
)

// Handler serves the machines' paths.
type Handler struct {
	machines *machines.Service
	catalog  *products.Catalog
	// loc is the zone the server keeps its calendar in, for the date in the
	// name of a CSV.
	loc *time.Location
}

// NewHandler returns the handler.
func NewHandler(machinesService *machines.Service, catalog *products.Catalog, loc *time.Location) *Handler {
	return &Handler{machines: machinesService, catalog: catalog, loc: loc}
}

// machineResponse is a machine's page: the machine, with its requests of the
// last 30 days, newest first.
type machineResponse struct {
	views.Machine
	History []views.Request `json:"history"`
}

// noteRequest replaces a machine's note. Note is required, and may be empty,
// which clears it: a body without it is a mistake, not a request to clear.
type noteRequest struct {
	Note *string `json:"note" binding:"required"`
}

// forgetRequest forgets the machines with the given ids: those chosen on the
// list.
type forgetRequest struct {
	IDs []uint64 `json:"ids" binding:"required,min=1,max=1000,dive,gt=0"`
}

type forgetResponse struct {
	Forgotten int64 `json:"forgotten"`
}

// listOptions reads what the list is narrowed and ordered by. As everywhere
// in the API, a value it does not know is not an error: an unknown show is
// every machine, and an unknown sort the newest first.
func listOptions(c *gin.Context, now time.Time) machines.ListOptions {
	limit, offset := response.PageParams(c)
	return machines.ListOptions{
		Show:    c.Query("show"),
		Search:  c.Query("q"),
		Product: c.Query("product"),
		Sort:    c.Query("sort"),
		Limit:   limit,
		Offset:  offset,
		Now:     now,
	}
}
