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

package api_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/goactivate/activate/build"
)

func newRouter(t *testing.T) *gin.Engine {
	t.Helper()
	return newStack(t).engine
}

// TestRouteTable asserts the complete set of routes. A new endpoint needs a
// line here, which is the point: adding a route is a decision someone should
// see in review, including which tier it was registered on. Every route under
// /api/v1 is on the version's one tier (api/v1/routes.go).
func TestRouteTable(t *testing.T) {
	want := []string{
		"DELETE /api/v1/machines/:name",
		"GET /activate.ps1",
		"GET /api/v1/connect/dns",
		"GET /api/v1/data",
		"GET /api/v1/data/backup",
		"GET /api/v1/events",
		"GET /api/v1/machines",
		"GET /api/v1/machines.csv",
		"GET /api/v1/machines/:name",
		"GET /api/v1/overview",
		"GET /api/v1/products",
		"GET /api/v1/requests",
		"GET /api/v1/requests.csv",
		"GET /api/v1/requests/:id",
		"GET /api/v1/requests/counts",
		"GET /api/v1/server",
		"GET /api/v1/settings",
		"GET /health",
		"POST /api/v1/data/start-over",
		"POST /api/v1/machines/forget",
		"POST /api/v1/server/retry",
		"POST /api/v1/server/self-test",
		"POST /api/v1/settings/identity",
		"PUT /api/v1/machines/:name/note",
		"PUT /api/v1/settings/data",
		"PUT /api/v1/settings/server",
	}
	// The interface's own files at the root are routes only in a binary built
	// with the interface (api/ui), and the Go tests run with it and without.
	if build.HasSPA() {
		want = append(want, "GET /favicon.ico", "GET /robots.txt")
		sort.Strings(want)
	}

	var got []string
	for _, r := range newRouter(t).Routes() {
		got = append(got, r.Method+" "+r.Path)
	}
	sort.Strings(got)

	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("route table changed:\n got: %v\nwant: %v", got, want)
	}
}

func TestHealth(t *testing.T) {
	rec := do(newRouter(t), http.MethodGet, "/health", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"status":"ok"`) {
		t.Fatalf("health = %d %s", rec.Code, rec.Body)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("/health must never be cached")
	}
}

// An API path that is not one answers as the API does. A path outside the API
// is the web interface's, which answers it with its page when it is compiled
// in (api/ui tests that), so this asks under /api/ to hold either way.
func TestUnknownPathIsAJSON404(t *testing.T) {
	rec := do(newRouter(t), http.MethodGet, "/api/v1/nope", "")
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), `"code":"not_found"`) {
		t.Fatalf("unknown path must 404 as JSON, got %d %s", rec.Code, rec.Body)
	}
}

func do(r http.Handler, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequestWithContext(context.Background(), method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}
