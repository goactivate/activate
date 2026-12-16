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

package overview

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/goactivate/activate/api/v1/views"
	"github.com/goactivate/activate/middlewares/response"
)

// GetOverview answers the overview, as it stands now.
func (h *Handler) GetOverview(c *gin.Context) {
	ctx := c.Request.Context()
	now := time.Now()
	var out overviewResponse

	counts, err := h.machines.Count(ctx, now)
	if err != nil {
		response.Fail(c, err)
		return
	}
	out.Counts = views.CountsOf(counts)

	requests, err := h.machines.CountRequests(ctx, h.loc, now)
	if err != nil {
		response.Fail(c, err)
		return
	}
	out.Requests = views.RequestCountsOf(requests)

	if m, err := h.machines.Newest(ctx); err != nil {
		response.Fail(c, err)
		return
	} else if m != nil {
		out.Newest = &newest{Name: m.Name, FirstSeen: m.FirstSeen}
	}

	days, err := h.machines.PerDay(ctx, chartDays, h.loc, now)
	if err != nil {
		response.Fail(c, err)
		return
	}
	out.Days = make([]day, 0, len(days))
	for _, d := range days {
		out.Days = append(out.Days, day{Date: d.Date.Format(time.DateOnly), Windows: d.Windows, Office: d.Office})
	}

	clock, err := h.machines.ClockOff(ctx)
	if err != nil {
		response.Fail(c, err)
		return
	}
	out.ClockOff = make([]clockMachine, 0, min(len(clock), clockOff))
	for _, m := range clock[:min(len(clock), clockOff)] {
		out.ClockOff = append(out.ClockOff, clockMachine{Name: m.Name, ClockSkew: m.ClockSkew, LastSeen: m.LastSeen})
	}

	knocks, err := h.machines.Knocks(ctx, now.AddDate(0, 0, -knockDays))
	if err != nil {
		response.Fail(c, err)
		return
	}
	out.Knocks = make([]knock, 0, len(knocks))
	for _, k := range knocks {
		out.Knocks = append(out.Knocks, knock{Address: k.Address, Times: k.Times, First: k.First, Last: k.Last})
	}

	recent, err := h.machines.Latest(ctx, latest)
	if err != nil {
		response.Fail(c, err)
		return
	}
	out.Latest = views.Requests(h.catalog, recent)

	uses, err := h.machines.InUse(ctx)
	if err != nil {
		response.Fail(c, err)
		return
	}
	out.InUse = make([]productInUse, 0, min(len(uses), inUse))
	for _, u := range uses[:min(len(uses), inUse)] {
		out.InUse = append(out.InUse, productInUse{Product: views.ProductOf(h.catalog, u.SKUID, ""), Machines: u.Machines})
	}

	response.OK(c, out)
}
