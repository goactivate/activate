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
func SecurityHeaders(hstsEnabled bool) gin.HandlerFunc {
	// script-src allows 'unsafe-inline' for one reason: index.html carries a
	// synchronous inline script that reads the stored theme preference and sets
	// data-bs-theme before the first stylesheet is applied. Without it the page
	// paints light and then flips to dark, on every load, for every dark-theme
	// user. A nonce would be the correct fix and needs the HTML to be templated
	// per request rather than served as a static embedded asset.
	//
	// connect-src 'self' is the control that matters most here. The session
	// token is readable by JavaScript, so this is what stops an injected script
	// from being able to send it anywhere.
	csp := strings.Join([]string{
		"default-src 'self'",
		"base-uri 'self'",
		"script-src 'self' 'unsafe-inline'",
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
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), interest-cohort=()")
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
