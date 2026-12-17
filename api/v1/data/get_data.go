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

package data

import (
	"github.com/gin-gonic/gin"

	"github.com/goactivate/activate/middlewares/response"
)

// GetData answers how much Activate keeps, and where.
func (h *Handler) GetData(c *gin.Context) {
	size, err := h.machines.Measure(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	out := dataResponse{Machines: size.Machines, Requests: size.Requests, Bytes: size.Bytes, File: h.file}
	oldest, found, err := h.machines.Oldest(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	if found {
		out.Oldest = &oldest
	}
	response.OK(c, out)
}
