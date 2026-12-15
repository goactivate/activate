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

	"github.com/goactivate/activate/middlewares/response"
)

// GetMachinesCSV answers the machines the list shows, every page of them, as
// a CSV file with a row for each product of each machine.
func (h *Handler) GetMachinesCSV(c *gin.Context) {
	now := time.Now()
	opts := listOptions(c, now)
	name := "activate-machines-" + now.In(h.loc).Format(time.DateOnly) + ".csv"
	d := response.Attachment(c, name, "text/csv; charset=utf-8")
	if err := h.machines.WriteMachinesCSV(c.Request.Context(), d, opts); err != nil {
		d.Fail(err)
	}
}
