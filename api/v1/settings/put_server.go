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

package settings

import (
	"github.com/gin-gonic/gin"

	"github.com/goactivate/activate/middlewares/response"
	"github.com/goactivate/activate/services/settings"
)

// PutServer saves Settings › Server's form, and answers every setting as it
// now stands. A refusal names the field it is about in its details.
func (h *Handler) PutServer(c *gin.Context) {
	var req serverSettings
	if !response.Bind(c, &req) {
		return
	}
	err := h.settings.SaveServer(c.Request.Context(), settings.ServerInput{
		Address:     req.Address,
		Port:        req.Port,
		Domain:      req.Domain,
		LCID:        req.LCID,
		RenewalDays: req.RenewalDays,
		RetryHours:  req.RetryHours,
		ClientCount: req.ClientCount,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, h.current())
}
