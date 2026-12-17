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
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/goactivate/activate/apierr"
	"github.com/goactivate/activate/middlewares/response"
)

// PostStartOver deletes every machine and every request, once confirm is the
// words "start over". The settings and the identity stay.
func (h *Handler) PostStartOver(c *gin.Context) {
	var req startOverRequest
	if !response.Bind(c, &req) {
		return
	}
	if !strings.EqualFold(strings.TrimSpace(req.Confirm), confirmation) {
		response.Fail(c, apierr.Validation("type %q to confirm", confirmation).WithDetails(map[string]any{"field": "confirm"}))
		return
	}
	if err := h.machines.DeleteAll(c.Request.Context()); err != nil {
		response.Fail(c, err)
		return
	}
	response.NoContent(c)
}
