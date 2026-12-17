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

// Package apierr is the vocabulary of errors the API can return.
//
// Services return these; handlers do not translate them. The alternative — each
// handler mapping its service's errors onto status codes — means the same
// condition becomes a 404 in one endpoint and a 400 in another, and nobody
// notices because no single file shows both.
//
// The Code on each error is part of the API contract. Clients branch on it, so
// the string is as much an interface as the JSON field names are: add codes
// freely, never repurpose one.
package apierr

import (
	"errors"
	"fmt"
	"net/http"
)

// Code is a stable, machine-readable identifier for a class of failure.
type Code string

// The codes. Grouped by the status they map to.
const (
	CodeBadRequest   Code = "bad_request"
	CodeValidation   Code = "validation_failed"
	CodeUnauthorized Code = "unauthorized"
	CodeForbidden    Code = "forbidden"
	CodeNotFound     Code = "not_found"
	CodeConflict     Code = "conflict"
	CodeInUse        Code = "in_use"
	CodeRateLimited  Code = "rate_limited"
	CodeInternal     Code = "internal_error"
	CodeUnavailable  Code = "unavailable"
)

// Error is an API-level failure: something a client can be told about.
//
// Wrapped holds the underlying cause. It is never serialised — a client is told
// what went wrong in terms of its own request, and the driver error that
// produced it goes to the log, where it is useful and not a disclosure.
type Error struct {
	Code    Code
	Status  int
	Message string
	Details map[string]any
	Wrapped error
}

func (e *Error) Error() string {
	if e.Wrapped != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Wrapped)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *Error) Unwrap() error { return e.Wrapped }

// WithDetails attaches structured detail to the error, for the cases where a
// sentence is not enough — which field failed validation, what is still
// referencing the row being deleted.
func (e *Error) WithDetails(details map[string]any) *Error {
	e.Details = details
	return e
}

// Wrap attaches the underlying cause, for the log.
func (e *Error) Wrap(err error) *Error {
	e.Wrapped = err
	return e
}

// As returns err as an *Error, and whether it was one.
func As(err error) (*Error, bool) {
	var e *Error
	ok := errors.As(err, &e)
	return e, ok
}

// BadRequest is a request the server could not act on: malformed JSON, a path
// parameter that is not a number.
func BadRequest(format string, args ...any) *Error {
	return &Error{Code: CodeBadRequest, Status: http.StatusBadRequest, Message: fmt.Sprintf(format, args...)}
}

// Validation is a well-formed request whose contents are not acceptable.
//
// Distinct from BadRequest because the client can act on it differently: a
// validation failure names a field the user can correct, a bad request means
// the client itself is wrong.
func Validation(format string, args ...any) *Error {
	return &Error{Code: CodeValidation, Status: http.StatusUnprocessableEntity, Message: fmt.Sprintf(format, args...)}
}

// Unauthorized means the caller is not authenticated.
func Unauthorized(format string, args ...any) *Error {
	return &Error{Code: CodeUnauthorized, Status: http.StatusUnauthorized, Message: fmt.Sprintf(format, args...)}
}

// Forbidden means the caller is authenticated but not permitted.
func Forbidden(format string, args ...any) *Error {
	return &Error{Code: CodeForbidden, Status: http.StatusForbidden, Message: fmt.Sprintf(format, args...)}
}

// NotFound means the addressed resource does not exist.
func NotFound(format string, args ...any) *Error {
	return &Error{Code: CodeNotFound, Status: http.StatusNotFound, Message: fmt.Sprintf(format, args...)}
}

// Conflict means the request collides with existing state — a duplicate name,
// a concurrent modification.
func Conflict(format string, args ...any) *Error {
	return &Error{Code: CodeConflict, Status: http.StatusConflict, Message: fmt.Sprintf(format, args...)}
}

// InUse means the resource cannot be removed because something references it.
//
// Separate from Conflict despite sharing a status: it is the single most common
// failed delete in a system built on inheritance, and a client that can
// recognise it can offer to show what is still pointing at the row.
func InUse(format string, args ...any) *Error {
	return &Error{Code: CodeInUse, Status: http.StatusConflict, Message: fmt.Sprintf(format, args...)}
}

// RateLimited means the caller should slow down.
func RateLimited(format string, args ...any) *Error {
	return &Error{Code: CodeRateLimited, Status: http.StatusTooManyRequests, Message: fmt.Sprintf(format, args...)}
}

// Internal is an unexpected failure.
//
// The message is deliberately fixed and uninformative. Everything worth knowing
// about a 500 belongs in the log, correlated by request ID; putting it in the
// response only tells an unauthenticated caller about the internals.
func Internal(err error) *Error {
	return &Error{
		Code:    CodeInternal,
		Status:  http.StatusInternalServerError,
		Message: "internal error",
		Wrapped: err,
	}
}

// Unavailable means a dependency the request needed is down.
func Unavailable(format string, args ...any) *Error {
	return &Error{Code: CodeUnavailable, Status: http.StatusServiceUnavailable, Message: fmt.Sprintf(format, args...)}
}
