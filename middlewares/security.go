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
	"strings"

	"github.com/gin-gonic/gin"
)

// SecurityHeaders sets the response headers that constrain what a browser will
// do with this origin.
//
// The server hosts its own single-page application, so the policy can be strict
// in a way a general-purpose API's cannot: everything is same-origin, and there
// is no third-party script to make room for.
//
// scriptHashes are the CSP hashes of the page's inline scripts (api/ui works
// them out from the built page at startup). The page has one, which sets the
// colour mode before the first paint, so that somebody who chose dark does not
// see a white flash on every load. Allowing exactly that script, by its hash,
// is what lets script-src leave out 'unsafe-inline', so a script somebody
// manages to inject into a page does not run.
func SecurityHeaders(hstsEnabled bool, scriptHashes ...string) gin.HandlerFunc {
	// style-src keeps 'unsafe-inline': Bootstrap and Vue set styles on elements
	// as the page runs (a tooltip placed where the pointer is), and a style
	// cannot run code.
	//
	// connect-src 'self' is the control that matters most after script-src: it
	// stops a script that does run from sending what it can read on the page
	// (the network's machines and addresses) to another origin.
	csp := strings.Join([]string{
		"default-src 'self'",
		"base-uri 'self'",
		strings.Join(append([]string{"script-src", "'self'"}, scriptHashes...), " "),
		"style-src 'self' 'unsafe-inline'",
		"img-src 'self' data:",
		"font-src 'self' data:",
		"connect-src 'self'",
		"form-action 'self'",
		"frame-ancestors 'none'",
		"object-src 'none'",
	}, "; ")

	return func(c *gin.Context) {
		h := c.Writer.Header()
		h.Set("Content-Security-Policy", csp)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		// Only features browsers know are named: Chrome warns in the console of
		// every page about one it does not, as it did about interest-cohort once
		// it dropped the trial that feature belonged to.
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")

		// HSTS is opt-in because it is sticky and unrecoverable from the server
		// side: a browser that has seen it refuses plain HTTP to this host for
		// max-age seconds regardless of what the server later says. Sending it
		// from a deployment that is not fully on HTTPS locks people out.
		if hstsEnabled {
			h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}

		c.Next()
	}
}
