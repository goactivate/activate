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

package response

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/goactivate/activate/apierr"
)

// Context keys shared between the middleware and this package.
//
// They live here rather than in the middlewares package because response reads
// them and middlewares writes them; putting them in middlewares would make
// response import it, and middlewares already imports response to write its own
// error bodies.
const (
	// RequestIDKey holds the per-request identifier.
	RequestIDKey = "activate.request_id"
	// LoggerKey holds the per-request logger.
	LoggerKey = "activate.logger"
	// PrincipalKey holds the authenticated caller.
	PrincipalKey = "activate.principal"
)

// RequestID returns the identifier for this request, or "" if none was set.
func RequestID(c *gin.Context) string {
	if c == nil {
		return ""
	}
	if v, ok := c.Get(RequestIDKey); ok {
		if id, ok := v.(string); ok {
			return id
		}
	}
	return ""
}

// Bind decodes and validates a JSON body into dst, writing a 422 and returning
// false if it fails.
//
// The binding error is passed through rather than replaced. It names the field
// and the tag that failed, which is exactly what the caller needs, and it is
// generated from the struct tags so it cannot drift from what is actually
// enforced.
func Bind(c *gin.Context, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		Fail(c, apierr.Validation("%s", err.Error()).Wrap(err))
		return false
	}
	return true
}

// PathID reads a positive integer path parameter, writing a 400 and returning
// false if it is missing or not one.
func PathID(c *gin.Context, name string) (uint64, bool) {
	raw := c.Param(name)
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || id == 0 {
		Fail(c, apierr.BadRequest("%s must be a positive integer, got %q", name, raw).Wrap(err))
		return 0, false
	}
	return id, true
}

// QueryInt reads an integer query parameter, returning def when it is absent or
// unparseable.
//
// Query parameters clamp rather than reject, throughout. A limit of 100000 is
// a client asking for everything, not a client making a mistake, and answering
// it with the maximum page is more useful than answering it with an error. The
// response echoes what was actually used, so nothing is hidden.
func QueryInt(c *gin.Context, name string, def int) int {
	raw := c.Query(name)
	if raw == "" {
		return def
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return def
	}
	return v
}

// Pagination bounds. Exported because handlers document them in their
// annotations and tests assert against them.
const (
	DefaultLimit = 50
	MaxLimit     = 500
)

// PageParams reads limit and offset from the query string, clamped to sane
// bounds. Named for the parameters rather than the result, so it does not
// collide with the Page envelope it feeds.
func PageParams(c *gin.Context) (limit, offset int) {
	limit = QueryInt(c, "limit", DefaultLimit)
	if limit <= 0 {
		limit = DefaultLimit
	}
	if limit > MaxLimit {
		limit = MaxLimit
	}

	offset = QueryInt(c, "offset", 0)
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}
