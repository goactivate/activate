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
	"time"

	"github.com/gin-gonic/gin"
)

// RequestLogger writes one line per completed request.
//
// The level is chosen by status class so that a log filtered to warnings shows
// the requests that failed and nothing else: 5xx at error, 4xx at warn, the
// rest at info.
func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		status := c.Writer.Status()
		log := Logger(c).With(
			"status", status,
			"duration_ms", time.Since(start).Milliseconds(),
			"bytes", c.Writer.Size(),
			"client_ip", c.ClientIP(),
		)

		// The matched route, not the URL. c.FullPath() is "/machines/:name"
		// where the path is "/machines/DESKTOP-01" — the first aggregates across
		// requests, the second produces one distinct value per machine and makes
		// the logs impossible to group.
		if route := c.FullPath(); route != "" {
			log = log.With("route", route)
		}

		switch {
		case status >= 500:
			log.Error("http")
		case status >= 400:
			log.Warn("http")
		default:
			log.Info("http")
		}
	}
}

// SkipPaths wraps a middleware so it does not run for the given paths.
//
// Health checks are the reason this exists. A liveness probe every few seconds
// produces more log lines than the actual traffic on a quiet server, and they
// carry no information: the probe failing is visible from the probe, not from
// this log.
func SkipPaths(h gin.HandlerFunc, paths ...string) gin.HandlerFunc {
	skip := make(map[string]struct{}, len(paths))
	for _, p := range paths {
		skip[p] = struct{}{}
	}
	return func(c *gin.Context) {
		if _, ok := skip[c.Request.URL.Path]; ok {
			c.Next()
			return
		}
		h(c)
	}
}
