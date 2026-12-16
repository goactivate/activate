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

// PostForget forgets the machines chosen on the list, and answers how many it
// forgot. An id that names no machine, because another browser forgot it
// first, is passed over.
func (h *Handler) PostForget(c *gin.Context) {
	var req forgetRequest
	if !response.Bind(c, &req) {
		return
	}
	n, err := h.machines.Forget(c.Request.Context(), req.IDs...)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, forgetResponse{Forgotten: n})
}
