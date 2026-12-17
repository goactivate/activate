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
	"github.com/gin-gonic/gin"

	"github.com/goactivate/activate/api/v1/views"
	"github.com/goactivate/activate/middlewares/response"
)

// GetRequests answers a page of the requests, newest first, narrowed by show
// (windows, office or problems) and q (a machine's name, an address or a
// product).
func (h *Handler) GetRequests(c *gin.Context) {
	f := filter(c)
	list, total, err := h.machines.Requests(c.Request.Context(), f)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Paginated(c, views.Requests(h.catalog, list), total, f.Limit, f.Offset)
}
