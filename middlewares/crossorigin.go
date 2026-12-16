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

	"github.com/gin-gonic/gin"

	"github.com/goactivate/activate/apierr"
	"github.com/goactivate/activate/middlewares/response"
)

// CrossOrigin refuses a state-changing request that a browser sent from
// another site, which is what cross-site request forgery is.
//
// Activate has no sign-in, so there is no session for a forged request to
// borrow, but a page anywhere on the internet can still make a visitor's
// browser send a request to an address inside their network: "start over",
// from a link in an email. The browser says where a request came from, in
// Sec-Fetch-Site, or failing that in Origin, and this refuses one that is not
// from Activate's own pages. A request with neither is not from a browser
// (curl, a script) and goes through: no browser can be made to send one
// without them. The API takes only JSON besides, which a form on another site
// cannot send without asking first.
func CrossOrigin() gin.HandlerFunc {
	protection := http.NewCrossOriginProtection()
	return func(c *gin.Context) {
		if err := protection.Check(c.Request); err != nil {
			response.Fail(c, apierr.Forbidden("Requests from other sites are not accepted.").Wrap(err))
			return
		}
		c.Next()
	}
}

// NoStore marks every response as one never to keep. The API's answers are the
// network's machines and what they asked, as they are now: a copy kept by a
// proxy or by the browser's back-forward cache is out of date at once, and the
// pages refresh from the server rather than from a copy.
func NoStore() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Next()
	}
}
