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
	"github.com/gin-gonic/gin"

	"github.com/goactivate/activate/middlewares/response"
)

// PostSelfTest has Activate ask its own KMS port to activate a made-up machine,
// once in each version of the protocol, and answers how each went. Nothing of
// the test is recorded (see selftest).
func (h *Handler) PostSelfTest(c *gin.Context) {
	results, err := h.tester.Run(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Items(c, testResults(results))
}
