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
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/goactivate/activate/middlewares"
)

// A browser's state-changing request from another site is refused; a read, a
// request from the page's own origin, and one from no browser at all go
// through.
func TestCrossOrigin(t *testing.T) {
	tests := []struct {
		name    string
		method  string
		headers map[string]string
		ok      bool
	}{
		{"the page's own", http.MethodPost, map[string]string{"Sec-Fetch-Site": "same-origin"}, true},
		{"the page's own, from an old browser", http.MethodPost, map[string]string{"Origin": "http://kms.example:8080"}, true},
		{"no browser", http.MethodPost, nil, true},
		{"a read from anywhere", http.MethodGet, map[string]string{"Sec-Fetch-Site": "cross-site", "Origin": "https://evil.example"}, true},
		{"another site", http.MethodPost, map[string]string{"Sec-Fetch-Site": "cross-site", "Origin": "https://evil.example"}, false},
		{"another site, from an old browser", http.MethodDelete, map[string]string{"Origin": "https://evil.example"}, false},
		{"a sibling address", http.MethodPut, map[string]string{"Sec-Fetch-Site": "same-site", "Origin": "http://wiki.example:8080"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := gin.New()
			r.Use(middlewares.CrossOrigin())
			r.Handle(tt.method, "/x", func(c *gin.Context) { c.Status(http.StatusNoContent) })
			req := httptest.NewRequestWithContext(t.Context(), tt.method, "http://kms.example:8080/x", nil)
			for k, v := range tt.headers {
				req.Header.Set(k, v)
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if ok := w.Code == http.StatusNoContent; ok != tt.ok {
				t.Fatalf("%s = %d %s, want let through %v", tt.method, w.Code, w.Body, tt.ok)
			}
			if !tt.ok && w.Code != http.StatusForbidden {
				t.Fatalf("refused with %d, want 403", w.Code)
			}
		})
	}
}

func TestNoStore(t *testing.T) {
	r := gin.New()
	r.Use(middlewares.NoStore())
	r.GET("/x", func(c *gin.Context) { c.Status(http.StatusOK) })
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/x", nil))
	if got := w.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q", got)
	}
}
