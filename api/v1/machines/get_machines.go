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

package machines

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/goactivate/activate/api/v1/views"
	"github.com/goactivate/activate/middlewares/response"
)

// GetMachines answers a page of the machines, narrowed by show (office, or
// look for those that need one), q (a name, an address or a machine ID) and
// product (a SKU ID), and ordered by sort (oldest, name or address; the newest
// first otherwise).
func (h *Handler) GetMachines(c *gin.Context) {
	now := time.Now()
	opts := listOptions(c, now)
	list, total, err := h.machines.List(c.Request.Context(), opts)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Paginated(c, views.Machines(h.catalog, list, now), total, opts.Limit, opts.Offset)
}
