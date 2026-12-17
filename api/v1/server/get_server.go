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

package server

import (
	"github.com/gin-gonic/gin"

	"github.com/goactivate/activate/middlewares/response"
)

// GetServer answers how the server stands, for the bar on every page and for
// the overview: whether machines are being answered, and where, and how many
// machines it knows.
func (h *Handler) GetServer(c *gin.Context) {
	body, err := h.status(c.Request.Context(), h.kms.Status())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, body)
}
