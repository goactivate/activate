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

// GetRequest answers one request, opened.
func (h *Handler) GetRequest(c *gin.Context) {
	id, ok := response.PathID(c, "id")
	if !ok {
		return
	}
	r, err := h.machines.Request(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, requestResponse{
		Request:            views.RequestOf(h.catalog, *r),
		CMID:               r.CMID,
		Application:        views.Application(r.AppID),
		Licence:            views.Licence(r.LicenseStatus),
		ClientsNeeded:      r.ClientsNeeded,
		ClockSkew:          int64(r.ClockSkew().Seconds()),
		EPID:               r.EPID,
		ClientCount:        r.ClientCount,
		RenewalInterval:    r.RenewalInterval,
		ActivationInterval: r.ActivationInterval,
		HWID:               r.HWID,
		ElapsedMicros:      r.ElapsedMicros,
	})
}
