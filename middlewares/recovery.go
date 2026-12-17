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

package middlewares

import (
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"

	"github.com/goactivate/activate/apierr"
	"github.com/goactivate/activate/middlewares/response"
)

// Recovery turns a panic in a handler into a logged 500.
//
// Gin's own recovery writes the stack to stderr in its own format and answers
// with an empty body. This one logs through slog with the request ID attached,
// so a panic is correlated with the request that caused it, and answers with
// the same error envelope as every other failure — a client should not have to
// parse a different shape for the one case it is least able to anticipate.
func Recovery() gin.HandlerFunc {
	return gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, recovered any) {
		Logger(c).Error("panic recovered",
			"panic", recovered,
			"stack", string(debug.Stack()),
			"client_ip", c.ClientIP(),
		)

		c.AbortWithStatusJSON(http.StatusInternalServerError, response.ErrorBody{
			Error:     "internal error",
			Code:      string(apierr.CodeInternal),
			RequestID: response.RequestID(c),
		})
	})
}
