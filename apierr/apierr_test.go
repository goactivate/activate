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

package apierr_test

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/goactivate/activate/apierr"
)

// The status each constructor maps to is part of the API contract. This table
// is the contract written down: changing a line here is changing what clients
// see, which is the point at which someone should have to think about it.
func TestConstructorStatusAndCode(t *testing.T) {
	tests := []struct {
		name       string
		err        *apierr.Error
		wantStatus int
		wantCode   apierr.Code
	}{
		{"bad request", apierr.BadRequest("x"), http.StatusBadRequest, apierr.CodeBadRequest},
		{"validation", apierr.Validation("x"), http.StatusUnprocessableEntity, apierr.CodeValidation},
		{"unauthorized", apierr.Unauthorized("x"), http.StatusUnauthorized, apierr.CodeUnauthorized},
		{"forbidden", apierr.Forbidden("x"), http.StatusForbidden, apierr.CodeForbidden},
		{"not found", apierr.NotFound("x"), http.StatusNotFound, apierr.CodeNotFound},
		{"conflict", apierr.Conflict("x"), http.StatusConflict, apierr.CodeConflict},
		{"in use", apierr.InUse("x"), http.StatusConflict, apierr.CodeInUse},
		{"rate limited", apierr.RateLimited("x"), http.StatusTooManyRequests, apierr.CodeRateLimited},
		{"internal", apierr.Internal(nil), http.StatusInternalServerError, apierr.CodeInternal},
		{"unavailable", apierr.Unavailable("x"), http.StatusServiceUnavailable, apierr.CodeUnavailable},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.err.Status != tc.wantStatus {
				t.Errorf("Status = %d, want %d", tc.err.Status, tc.wantStatus)
			}
			if tc.err.Code != tc.wantCode {
				t.Errorf("Code = %q, want %q", tc.err.Code, tc.wantCode)
			}
		})
	}
}

// InUse and Conflict share a status and must not share a code: the whole reason
// InUse exists is so a client can recognise "something still references this"
// and offer to show what.
func TestInUseIsDistinguishableFromConflict(t *testing.T) {
	if apierr.InUse("x").Code == apierr.Conflict("x").Code {
		t.Fatal("InUse and Conflict must have different codes despite sharing a status")
	}
}

func TestFormatting(t *testing.T) {
	err := apierr.NotFound("no boot entry named %q", "Debian-13-x86_64")
	if want := `no boot entry named "Debian-13-x86_64"`; err.Message != want {
		t.Fatalf("Message = %q, want %q", err.Message, want)
	}
}

func TestAs(t *testing.T) {
	base := apierr.Conflict("already exists")

	if got, ok := apierr.As(base); !ok || got != base {
		t.Fatal("As did not recognise an *Error")
	}

	// Wrapped by fmt.Errorf on the way up through a service, which is the shape
	// it actually arrives in.
	if got, ok := apierr.As(fmt.Errorf("creating group: %w", base)); !ok || got != base {
		t.Fatal("As did not find the *Error through a wrap")
	}

	if _, ok := apierr.As(errors.New("plain")); ok {
		t.Fatal("As matched a plain error")
	}
	if _, ok := apierr.As(nil); ok {
		t.Fatal("As matched nil")
	}
}

func TestUnwrap(t *testing.T) {
	cause := errors.New("connection refused")
	err := apierr.Unavailable("database is down").Wrap(cause)

	if !errors.Is(err, cause) {
		t.Fatal("errors.Is could not find the wrapped cause")
	}
	// The cause belongs in the log, so it must be in Error(); response.Fail is
	// what keeps it out of the body.
	if !strings.Contains(err.Error(), "connection refused") {
		t.Errorf("Error() = %q, want it to name the cause", err.Error())
	}
}

func TestWithDetails(t *testing.T) {
	err := apierr.Validation("interface is invalid").
		WithDetails(map[string]any{"field": "mac_address", "value": "not-a-mac"})

	if err.Details["field"] != "mac_address" {
		t.Fatalf("Details = %v", err.Details)
	}
}

// Internal must never describe itself. Everything worth knowing about a 500
// goes to the log, correlated by request ID; putting it in the response only
// tells an unauthenticated caller about the internals.
func TestInternalMessageIsOpaque(t *testing.T) {
	secret := errors.New("dial tcp 10.25.5.254:5432: connection refused")
	err := apierr.Internal(secret)

	if err.Message != "internal error" {
		t.Fatalf("Message = %q, want the fixed \"internal error\"", err.Message)
	}
	if strings.Contains(err.Message, "10.25.5.254") {
		t.Fatal("the internal error message leaked the cause")
	}
	if !errors.Is(err, secret) {
		t.Fatal("the cause must still be reachable for the log")
	}
}

func TestErrorStringWithoutCause(t *testing.T) {
	err := apierr.NotFound("nothing here")
	if got := err.Error(); got != "not_found: nothing here" {
		t.Fatalf("Error() = %q", got)
	}
}
