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

// Package response writes every HTTP response this API produces.
//
// One envelope for success, one for errors, one place that decides which status
// an error becomes. Handlers call OK, Created, Items, Paginated or Fail and do
// not build a body themselves, which is what keeps the shape of the API a
// property of the codebase rather than of whoever wrote the newest endpoint.
package response

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/goactivate/activate/apierr"
	"github.com/goactivate/activate/db"
)

// ErrorBody is the body of every non-2xx response.
type ErrorBody struct {
	Error     string         `json:"error"`
	Code      string         `json:"code"`
	Details   map[string]any `json:"details,omitempty"`
	RequestID string         `json:"request_id,omitempty"`
}

// List is the body of an unpaginated collection.
//
// A bare JSON array would be shorter and is a mistake: there is nowhere to add
// a field later without breaking every client, and an array at the top level of
// a response has its own history of problems.
type List[T any] struct {
	Items []T `json:"items"`
}

// Page is the body of a paginated collection. It echoes the limit and offset
// actually used, which will differ from what was asked for whenever the request
// exceeded a bound.
type Page[T any] struct {
	Items  []T   `json:"items"`
	Total  int64 `json:"total"`
	Limit  int   `json:"limit"`
	Offset int   `json:"offset"`
}

// OK writes 200 with body.
func OK(c *gin.Context, body any) { c.JSON(http.StatusOK, body) }

// Created writes 201 with body.
func Created(c *gin.Context, body any) { c.JSON(http.StatusCreated, body) }

// NoContent writes 204.
func NoContent(c *gin.Context) { c.Status(http.StatusNoContent) }

// Items writes 200 with a collection.
//
// A nil slice is normalised to an empty one so the field is always [] and never
// null. Clients that iterate the result without a nil check are the majority,
// and there is no reason to make them wrong.
func Items[T any](c *gin.Context, items []T) {
	if items == nil {
		items = []T{}
	}
	c.JSON(http.StatusOK, List[T]{Items: items})
}

// Paginated writes 200 with a page of a collection.
func Paginated[T any](c *gin.Context, items []T, total int64, limit, offset int) {
	if items == nil {
		items = []T{}
	}
	c.JSON(http.StatusOK, Page[T]{Items: items, Total: total, Limit: limit, Offset: offset})
}

// Fail writes the response for err and aborts the handler chain.
//
// This is the only function that decides what an error becomes on the wire.
func Fail(c *gin.Context, err error) {
	status, body := translate(c, err)

	log := loggerFrom(c)
	switch {
	case status >= http.StatusInternalServerError:
		// The wrapped cause is logged and not sent. This line and the response
		// share a request_id, which is what connects a user's report to the
		// actual failure.
		log.Error("request failed", "error", err, "code", body.Code, "status", status)
	default:
		log.Debug("request rejected", "error", err, "code", body.Code, "status", status)
	}

	c.AbortWithStatusJSON(status, body)
}

func translate(c *gin.Context, err error) (int, ErrorBody) {
	body := ErrorBody{RequestID: RequestID(c)}

	if apiErr, ok := apierr.As(err); ok {
		body.Error = apiErr.Message
		body.Code = string(apiErr.Code)
		body.Details = apiErr.Details
		return apiErr.Status, body
	}

	switch {
	// Errors that arrive from GORM without a service having classified them.
	// Mapping them here rather than at each call site means a repository method
	// that forgets to wrap still produces a sensible status.
	case db.IsNotFound(err):
		body.Error = "not found"
		body.Code = string(apierr.CodeNotFound)
		return http.StatusNotFound, body

	case db.IsDuplicateKey(err):
		body.Error = "already exists"
		body.Code = string(apierr.CodeConflict)
		return http.StatusConflict, body

	case db.IsForeignKeyViolation(err):
		body.Error = "still referenced by another record"
		body.Code = string(apierr.CodeInUse)
		return http.StatusConflict, body

	// The client hung up. 499 is nginx's, not an IANA code, and it is used here
	// for the same reason nginx invented it: this is not a server error and
	// counting it as one makes every error-rate alert lie during a deploy.
	case errors.Is(err, context.Canceled):
		body.Error = "client closed request"
		body.Code = "client_closed_request"
		return 499, body

	case errors.Is(err, context.DeadlineExceeded):
		body.Error = "request timed out"
		body.Code = string(apierr.CodeUnavailable)
		return http.StatusGatewayTimeout, body
	}

	body.Error = "internal error"
	body.Code = string(apierr.CodeInternal)
	return http.StatusInternalServerError, body
}

// loggerFrom returns the per-request logger, or the default if none was
// installed — which happens in tests that exercise a handler without the
// middleware chain, and should not panic.
func loggerFrom(c *gin.Context) *slog.Logger {
	if c == nil {
		return slog.Default()
	}
	if v, ok := c.Get(LoggerKey); ok {
		if log, ok := v.(*slog.Logger); ok {
			return log
		}
	}
	return slog.Default()
}
