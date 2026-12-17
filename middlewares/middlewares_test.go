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

package middlewares_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/goactivate/activate/middlewares"
)

func init() { gin.SetMode(gin.TestMode) }

// capture returns a logger writing JSON into buf, so a test can assert on the
// lines that were actually emitted rather than on the code that emits them.
func capture() (*slog.Logger, *bytes.Buffer) {
	var buf bytes.Buffer
	return slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})), &buf
}

func lines(t *testing.T, buf *bytes.Buffer) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, raw := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		if raw == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(raw), &m); err != nil {
			t.Fatalf("log line is not JSON: %q", raw)
		}
		out = append(out, m)
	}
	return out
}

func TestRecoveryTurnsPanicIntoLoggedJSON(t *testing.T) {
	log, buf := capture()

	r := gin.New()
	r.Use(middlewares.RequestID(log), middlewares.Recovery())
	r.GET("/boom", func(*gin.Context) { panic("kaboom") })

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/boom", nil))

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", w.Code)
	}

	// The same envelope as every other failure: a client should not have to
	// parse a different shape for the one case it is least able to anticipate.
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("panic response is not JSON: %s", w.Body)
	}
	if body["code"] != "internal_error" {
		t.Errorf("code = %v", body["code"])
	}
	if body["request_id"] == "" {
		t.Error("no request_id; the panic cannot be correlated with its log line")
	}

	found := false
	for _, l := range lines(t, buf) {
		if l["msg"] == "panic recovered" {
			found = true
			if l["stack"] == nil || l["stack"] == "" {
				t.Error("the panic was logged without a stack")
			}
			if l["request_id"] != body["request_id"] {
				t.Error("the log line and the response carry different request IDs")
			}
		}
	}
	if !found {
		t.Fatalf("no panic was logged:\n%s", buf)
	}
}

// A log filtered to warnings should show the requests that failed and nothing
// else.
func TestRequestLoggerLevelsByStatus(t *testing.T) {
	tests := []struct {
		status    int
		wantLevel string
	}{
		{http.StatusOK, "INFO"},
		{http.StatusNotFound, "WARN"},
		{http.StatusUnprocessableEntity, "WARN"},
		{http.StatusInternalServerError, "ERROR"},
	}

	for _, tc := range tests {
		t.Run(http.StatusText(tc.status), func(t *testing.T) {
			log, buf := capture()

			r := gin.New()
			r.Use(middlewares.RequestID(log), middlewares.RequestLogger())
			r.GET("/x", func(c *gin.Context) { c.Status(tc.status) })

			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/x", nil))

			got := lines(t, buf)
			if len(got) != 1 {
				t.Fatalf("got %d log lines, want 1:\n%s", len(got), buf)
			}
			if got[0]["level"] != tc.wantLevel {
				t.Errorf("level = %v, want %v", got[0]["level"], tc.wantLevel)
			}
			if got[0]["msg"] != "http" {
				t.Errorf("msg = %v, want http", got[0]["msg"])
			}
		})
	}
}

// The matched route, not the URL: c.FullPath() aggregates across requests,
// where the path produces one distinct value per system.
func TestRequestLoggerRecordsRouteNotPath(t *testing.T) {
	log, buf := capture()

	r := gin.New()
	r.Use(middlewares.RequestID(log), middlewares.RequestLogger())
	r.GET("/systems/:id", func(c *gin.Context) { c.Status(http.StatusOK) })

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/systems/42", nil))

	got := lines(t, buf)[0]
	if got["route"] != "/systems/:id" {
		t.Errorf("route = %v, want the template", got["route"])
	}
	if got["path"] != "/systems/42" {
		t.Errorf("path = %v, want the concrete path", got["path"])
	}
}

// A liveness probe every few seconds produces more lines than the real traffic
// on a quiet server, and carries no information.
func TestSkipPaths(t *testing.T) {
	log, buf := capture()

	r := gin.New()
	r.Use(middlewares.RequestID(log), middlewares.SkipPaths(middlewares.RequestLogger(), "/health"))
	r.GET("/health", func(c *gin.Context) { c.Status(http.StatusOK) })
	r.GET("/other", func(c *gin.Context) { c.Status(http.StatusOK) })

	for _, path := range []string{"/health", "/health", "/other"} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
	}

	got := lines(t, buf)
	if len(got) != 1 {
		t.Fatalf("got %d lines, want only the one for /other:\n%s", len(got), buf)
	}
	if got[0]["path"] != "/other" {
		t.Errorf("logged %v, want /other", got[0]["path"])
	}
}

func TestLoggerFallsBackWithoutMiddleware(t *testing.T) {
	// A handler unit test does not run the middleware chain, and this must not
	// panic there.
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	if middlewares.Logger(c) == nil {
		t.Fatal("Logger returned nil instead of the default")
	}
}

func TestSecurityHeadersHSTSIsOptIn(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		r := gin.New()
		r.Use(middlewares.SecurityHeaders(enabled))
		r.GET("/x", func(c *gin.Context) { c.Status(http.StatusOK) })

		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/x", nil))

		got := w.Header().Get("Strict-Transport-Security")
		if enabled && got == "" {
			t.Error("HSTS_ENABLED is set but no header was sent")
		}
		if !enabled && got != "" {
			t.Errorf("HSTS sent when not enabled: %q", got)
		}
	}
}

func TestSecurityHeadersCSP(t *testing.T) {
	r := gin.New()
	r.Use(middlewares.SecurityHeaders(false, "'sha256-theme'"))
	r.GET("/x", func(c *gin.Context) { c.Status(http.StatusOK) })

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/x", nil))

	csp := w.Header().Get("Content-Security-Policy")
	for _, want := range []string{
		"default-src 'self'",
		"script-src 'self' 'sha256-theme'", // the theme script, and no other inline one
		"connect-src 'self'",               // stops an injected script sending what it reads elsewhere
		"frame-ancestors 'none'",
		"object-src 'none'",
	} {
		if !strings.Contains(csp, want) {
			t.Errorf("CSP is missing %q: %s", want, csp)
		}
	}
	for _, directive := range strings.Split(csp, "; ") {
		if strings.HasPrefix(directive, "script-src") && strings.Contains(directive, "'unsafe-inline'") {
			t.Errorf("script-src allows any inline script: %s", directive)
		}
	}
}
