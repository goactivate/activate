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
	"github.com/goactivate/activate/services/machines"
)

// GetMachine answers a machine's page: the machine, its products, and its
// requests of the last 30 days.
func (h *Handler) GetMachine(c *gin.Context) {
	ctx := c.Request.Context()
	now := time.Now()
	m, err := h.machines.Get(ctx, c.Param("name"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	history, _, err := h.machines.Requests(ctx, machines.RequestFilter{
		MachineID: m.ID,
		Since:     now.AddDate(0, 0, -historyDays),
		Limit:     historyMost,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, machineResponse{
		Machine: views.MachineOf(h.catalog, *m, now),
		History: views.Requests(h.catalog, history),
	})
}
