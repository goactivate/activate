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
	"context"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/goactivate/activate/middlewares/response"
)

// retryWait bounds how long the overview's "Try again now" waits for the try.
// Taking a port is immediate, so this only matters when something is wrong.
const retryWait = 5 * time.Second

// PostRetry tries to take the KMS port at once, rather than at the next retry,
// and answers how the server stands after the try.
func (h *Handler) PostRetry(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), retryWait)
	defer cancel()
	st := h.kms.RetryNow(ctx)

	body, err := h.status(c.Request.Context(), st)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, body)
}
