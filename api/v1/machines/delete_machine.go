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
	"github.com/gin-gonic/gin"

	"github.com/goactivate/activate/middlewares/response"
)

// DeleteMachine forgets a machine, with its products and its requests. It
// keeps its activation, and if it asks again it is answered as usual and comes
// back as new.
func (h *Handler) DeleteMachine(c *gin.Context) {
	ctx := c.Request.Context()
	m, err := h.machines.Get(ctx, c.Param("name"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	if _, err := h.machines.Forget(ctx, m.ID); err != nil {
		response.Fail(c, err)
		return
	}
	response.NoContent(c)
}
