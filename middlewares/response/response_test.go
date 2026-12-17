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

package response_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/goactivate/activate/apierr"
	"github.com/goactivate/activate/middlewares/response"
)

func init() { gin.SetMode(gin.TestMode) }

// run invokes h as a handler and returns the recorded response.
func run(t *testing.T, h gin.HandlerFunc, req *http.Request) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	r := gin.New()
	r.Any("/t", h)
	r.Any("/t/:id", h)
	r.ServeHTTP(w, req)
	return w
}

func newReq(t *testing.T, method, path, body string) *http.Request {
	t.Helper()
	var r *http.Request
	if body == "" {
		r = httptest.NewRequestWithContext(t.Context(), method, path, nil)
	} else {
		r = httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
	}
	return r
}

func decode(t *testing.T, w *httptest.ResponseRecorder) response.ErrorBody {
	t.Helper()
	var body response.ErrorBody
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode %s: %v", w.Body, err)
	}
	return body
}

// Fail is the only place that decides what an error becomes on the wire, so
// this table is the whole of that mapping.
func TestFailTranslation(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{"api error keeps its status", apierr.Forbidden("nope"), http.StatusForbidden, "forbidden"},
		{"gorm not found", gorm.ErrRecordNotFound, http.StatusNotFound, "not_found"},
		{"gorm duplicate key", gorm.ErrDuplicatedKey, http.StatusConflict, "conflict"},
		{"gorm foreign key", gorm.ErrForeignKeyViolated, http.StatusConflict, "in_use"},
		// 499 is nginx's, not IANA's, and is used for the same reason: a client
		// that hung up is not a server error, and counting it as one makes
		// every error-rate alert lie during a deploy.
		{"client hung up", context.Canceled, 499, "client_closed_request"},
		{"deadline", context.DeadlineExceeded, http.StatusGatewayTimeout, "unavailable"},
		{"unclassified", errors.New("boom"), http.StatusInternalServerError, "internal_error"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := run(t, func(c *gin.Context) { response.Fail(c, tc.err) }, newReq(t, http.MethodGet, "/t", ""))

			if w.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d (body %s)", w.Code, tc.wantStatus, w.Body)
			}
			if got := decode(t, w).Code; got != tc.wantCode {
				t.Errorf("code = %q, want %q", got, tc.wantCode)
			}
		})
	}
}

// An unclassified error must not describe itself to the caller.
func TestFailDoesNotLeakInternalDetail(t *testing.T) {
	cause := errors.New("dial tcp 10.25.5.254:5432: connection refused")
	w := run(t, func(c *gin.Context) { response.Fail(c, cause) }, newReq(t, http.MethodGet, "/t", ""))

	if strings.Contains(w.Body.String(), "10.25.5.254") {
		t.Fatalf("the response leaked the cause: %s", w.Body)
	}
	if decode(t, w).Error != "internal error" {
		t.Errorf("error = %q, want the fixed message", decode(t, w).Error)
	}
}

func TestFailAborts(t *testing.T) {
	reached := false
	w := httptest.NewRecorder()
	r := gin.New()
	r.GET("/t",
		func(c *gin.Context) { response.Fail(c, apierr.NotFound("gone")); c.Next() },
		func(c *gin.Context) { reached = true },
	)
	r.ServeHTTP(w, newReq(t, http.MethodGet, "/t", ""))

	if reached {
		t.Fatal("Fail did not abort the chain; a later handler ran after the response was written")
	}
}

func TestItemsNeverReturnsNull(t *testing.T) {
	w := run(t, func(c *gin.Context) { response.Items(c, []string(nil)) }, newReq(t, http.MethodGet, "/t", ""))

	// Clients that iterate the result without a nil check are the majority, and
	// there is no reason to make them wrong.
	if got := w.Body.String(); !strings.Contains(got, `"items":[]`) {
		t.Fatalf("body = %s, want an empty array rather than null", got)
	}
}

func TestPaginatedEchoesEffectiveValues(t *testing.T) {
	w := run(t, func(c *gin.Context) {
		response.Paginated(c, []string{"a"}, 41, 10, 20)
	}, newReq(t, http.MethodGet, "/t", ""))

	var page response.Page[string]
	if err := json.Unmarshal(w.Body.Bytes(), &page); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if page.Total != 41 || page.Limit != 10 || page.Offset != 20 {
		t.Fatalf("page = %+v", page)
	}
}

func TestOKCreatedNoContent(t *testing.T) {
	if w := run(t, func(c *gin.Context) { response.OK(c, gin.H{"a": 1}) }, newReq(t, http.MethodGet, "/t", "")); w.Code != 200 {
		t.Errorf("OK wrote %d", w.Code)
	}
	if w := run(t, func(c *gin.Context) { response.Created(c, gin.H{"a": 1}) }, newReq(t, http.MethodPost, "/t", "")); w.Code != 201 {
		t.Errorf("Created wrote %d", w.Code)
	}
	if w := run(t, func(c *gin.Context) { response.NoContent(c) }, newReq(t, http.MethodDelete, "/t", "")); w.Code != 204 {
		t.Errorf("NoContent wrote %d", w.Code)
	}
}

func TestBind(t *testing.T) {
	type payload struct {
		Name string `json:"name" binding:"required"`
	}

	handler := func(c *gin.Context) {
		var p payload
		if !response.Bind(c, &p) {
			return
		}
		response.OK(c, p)
	}

	t.Run("valid", func(t *testing.T) {
		w := run(t, handler, newReq(t, http.MethodPost, "/t", `{"name":"Debian-13"}`))
		if w.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200 (body %s)", w.Code, w.Body)
		}
	})

	t.Run("missing required field", func(t *testing.T) {
		w := run(t, handler, newReq(t, http.MethodPost, "/t", `{}`))
		if w.Code != http.StatusUnprocessableEntity {
			t.Fatalf("status = %d, want 422", w.Code)
		}
		// The binding error names the field and the tag that failed, which is
		// generated from the struct and so cannot drift from what is enforced.
		if !strings.Contains(decode(t, w).Error, "Name") {
			t.Errorf("error does not name the field: %q", decode(t, w).Error)
		}
	})

	t.Run("malformed json", func(t *testing.T) {
		w := run(t, handler, newReq(t, http.MethodPost, "/t", `{`))
		if w.Code != http.StatusUnprocessableEntity {
			t.Fatalf("status = %d, want 422", w.Code)
		}
	})
}

func TestPathID(t *testing.T) {
	handler := func(c *gin.Context) {
		id, ok := response.PathID(c, "id")
		if !ok {
			return
		}
		response.OK(c, gin.H{"id": id})
	}

	tests := []struct {
		path   string
		status int
	}{
		{"/t/42", http.StatusOK},
		{"/t/0", http.StatusBadRequest}, // zero is never a valid key
		{"/t/-1", http.StatusBadRequest},
		{"/t/abc", http.StatusBadRequest},
	}

	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			w := run(t, handler, newReq(t, http.MethodGet, tc.path, ""))
			if w.Code != tc.status {
				t.Fatalf("GET %s = %d, want %d", tc.path, w.Code, tc.status)
			}
		})
	}
}

// Query parameters clamp rather than reject. A limit of 100000 is a client
// asking for everything, not a client making a mistake.
func TestPageParamsClamp(t *testing.T) {
	tests := []struct {
		query      string
		wantLimit  int
		wantOffset int
	}{
		{"", response.DefaultLimit, 0},
		{"?limit=10&offset=20", 10, 20},
		{"?limit=100000", response.MaxLimit, 0},
		{"?limit=0", response.DefaultLimit, 0},
		{"?limit=-5", response.DefaultLimit, 0},
		{"?offset=-5", response.DefaultLimit, 0},
		{"?limit=notanumber", response.DefaultLimit, 0},
	}

	for _, tc := range tests {
		t.Run(tc.query, func(t *testing.T) {
			var limit, offset int
			run(t, func(c *gin.Context) {
				limit, offset = response.PageParams(c)
				response.NoContent(c)
			}, newReq(t, http.MethodGet, "/t"+tc.query, ""))

			if limit != tc.wantLimit || offset != tc.wantOffset {
				t.Fatalf("limit, offset = %d, %d; want %d, %d", limit, offset, tc.wantLimit, tc.wantOffset)
			}
		})
	}
}

func TestQueryInt(t *testing.T) {
	var got int
	run(t, func(c *gin.Context) {
		got = response.QueryInt(c, "n", 7)
		response.NoContent(c)
	}, newReq(t, http.MethodGet, "/t?n=3", ""))
	if got != 3 {
		t.Errorf("QueryInt = %d, want 3", got)
	}

	run(t, func(c *gin.Context) {
		got = response.QueryInt(c, "missing", 7)
		response.NoContent(c)
	}, newReq(t, http.MethodGet, "/t", ""))
	if got != 7 {
		t.Errorf("QueryInt with no parameter = %d, want the default 7", got)
	}
}

func TestRequestIDIsEmptyWithoutMiddleware(t *testing.T) {
	// A handler unit test does not run the middleware chain, and this must not
	// panic there.
	var id string
	run(t, func(c *gin.Context) {
		id = response.RequestID(c)
		response.NoContent(c)
	}, newReq(t, http.MethodGet, "/t", ""))
	if id != "" {
		t.Errorf("RequestID = %q, want empty", id)
	}
	if response.RequestID(nil) != "" {
		t.Error("RequestID(nil) must be empty, not a panic")
	}
}
