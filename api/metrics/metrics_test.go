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

package metrics_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/goactivate/activate/api/metrics"
)

func init() { gin.SetMode(gin.TestMode) }

func TestNewRegistryPublishesBuildInfo(t *testing.T) {
	reg := metrics.NewRegistry("1.2.3")

	r := gin.New()
	r.GET("/metrics", reg.Handler())

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/metrics", nil))

	if !strings.Contains(w.Body.String(), `activate_build_info{goversion=`) {
		t.Fatalf("build info missing from:\n%s", w.Body)
	}
	if !strings.Contains(w.Body.String(), `version="1.2.3"`) {
		t.Errorf("build info does not carry the version")
	}
}

// Two registries must be able to coexist. A shared default registerer would
// panic on the second registration, which is what stops a test suite from
// building more than one server.
func TestRegistriesAreIndependent(t *testing.T) {
	_ = metrics.NewRegistry("a")
	_ = metrics.NewRegistry("b")
}

// The label must be the matched route, never the raw path: a label whose value
// is a system ID produces one time series per system, which is how a metrics
// backend is brought down by a monitoring change.
func TestMiddlewareLabelsByRouteNotPath(t *testing.T) {
	reg := metrics.NewRegistry("test")

	r := gin.New()
	r.Use(reg.Middleware())
	r.GET("/systems/:id", func(c *gin.Context) { c.Status(http.StatusOK) })
	r.GET("/metrics", reg.Handler())

	for _, id := range []string{"1", "2", "3"} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/systems/"+id, nil))
	}

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/metrics", nil))
	body := w.Body.String()

	if !strings.Contains(body, `route="/systems/:id"`) {
		t.Fatalf("no series labelled with the route template:\n%s", body)
	}
	for _, id := range []string{"1", "2", "3"} {
		if strings.Contains(body, `route="/systems/`+id+`"`) {
			t.Fatalf("a series was labelled with a concrete id (%s); this is unbounded cardinality", id)
		}
	}
}

func TestMiddlewareRecordsUnmatchedRoutes(t *testing.T) {
	reg := metrics.NewRegistry("test")

	r := gin.New()
	r.Use(reg.Middleware())
	r.GET("/metrics", reg.Handler())
	r.NoRoute(func(c *gin.Context) { c.Status(http.StatusNotFound) })

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/nothing/here", nil))

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/metrics", nil))
	if !strings.Contains(w.Body.String(), `route="unmatched"`) {
		t.Fatalf("unmatched requests are not counted:\n%s", w.Body)
	}
}

// Recorded outside Recovery, so a request whose handler panicked is still
// counted with the 500 that Recovery wrote.
func TestMiddlewareCountsPanickedRequests(t *testing.T) {
	reg := metrics.NewRegistry("test")

	r := gin.New()
	r.Use(reg.Middleware(), gin.Recovery())
	r.GET("/boom", func(*gin.Context) { panic("kaboom") })
	r.GET("/metrics", reg.Handler())

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/boom", nil))
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("panicking handler produced %d, want 500", w.Code)
	}

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/metrics", nil))
	if !strings.Contains(w.Body.String(), `route="/boom",status="500"`) {
		t.Fatalf("the panicking request was not counted with its real status:\n%s", w.Body)
	}
}

func TestRequireToken(t *testing.T) {
	tests := []struct {
		name       string
		configured string
		header     string
		wantStatus int
	}{
		{"no token configured is open", "", "", http.StatusOK},
		{"correct bearer", "s3cret", "Bearer s3cret", http.StatusOK},
		{"bare token without the scheme", "s3cret", "s3cret", http.StatusOK},
		{"wrong token", "s3cret", "Bearer nope", http.StatusUnauthorized},
		{"missing header", "s3cret", "", http.StatusUnauthorized},
		{"empty bearer", "s3cret", "Bearer ", http.StatusUnauthorized},
		{"case-sensitive", "s3cret", "Bearer S3CRET", http.StatusUnauthorized},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := gin.New()
			r.GET("/metrics", metrics.RequireToken(tc.configured), func(c *gin.Context) { c.Status(http.StatusOK) })

			w := httptest.NewRecorder()
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/metrics", nil)
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			r.ServeHTTP(w, req)

			if w.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d", w.Code, tc.wantStatus)
			}
		})
	}
}
