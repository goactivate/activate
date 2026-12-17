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

package requests

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/goactivate/activate/api/v1/views"
	"github.com/goactivate/activate/middlewares/response"
)

// GetCounts answers what the activity counts, for its filters and its line
// under the title.
func (h *Handler) GetCounts(c *gin.Context) {
	ctx := c.Request.Context()
	counts, err := h.machines.CountRequests(ctx, h.loc, time.Now())
	if err != nil {
		response.Fail(c, err)
		return
	}
	oldest, ok, err := h.machines.Oldest(ctx)
	if err != nil {
		response.Fail(c, err)
		return
	}
	out := countsResponse{RequestCounts: views.RequestCountsOf(counts), KeepDays: h.settings.Get().KeepRequestsDays}
	if ok {
		out.Oldest = &oldest
	}
	response.OK(c, out)
}
