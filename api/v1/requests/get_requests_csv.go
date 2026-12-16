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
	"time"

	"github.com/gin-gonic/gin"

	"github.com/goactivate/activate/middlewares/response"
)

// GetRequestsCSV answers the requests the list shows, every page of them, as a
// CSV file.
func (h *Handler) GetRequestsCSV(c *gin.Context) {
	name := "activate-requests-" + time.Now().In(h.loc).Format(time.DateOnly) + ".csv"
	d := response.Attachment(c, name, "text/csv; charset=utf-8")
	if err := h.machines.WriteRequestsCSV(c.Request.Context(), d, filter(c)); err != nil {
		d.Fail(err)
	}
}
