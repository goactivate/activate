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
)

// PostIdentity makes Activate a new identity, three ePIDs in the language the
// current ones carry and a hardware ID, given from the next request; and
// answers every setting as it now stands. Machines keep their activation, and
// each records the new identity when it next renews.
func (h *Handler) PostIdentity(c *gin.Context) {
	if err := h.settings.NewIdentity(c.Request.Context()); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, h.current())
}
