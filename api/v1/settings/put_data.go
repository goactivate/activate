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

// PutData saves Settings › Data's form, and answers every setting as it now
// stands.
func (h *Handler) PutData(c *gin.Context) {
	var req dataSettings
	if !response.Bind(c, &req) {
		return
	}
	err := h.settings.SaveData(c.Request.Context(), settings.DataInput{
		KeepRequestsDays: req.KeepRequestsDays,
		ForgetMachines:   req.ForgetMachines,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, h.current())
}
