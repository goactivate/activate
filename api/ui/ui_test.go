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

package ui

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/gin-gonic/gin"

	"github.com/goactivate/activate/testsupport"
)

const theme = "document.documentElement.dataset.bsTheme = 'dark';"

// built is a build as Vite makes one: the page, with one inline script, and
// assets named by their contents.
var built = fstest.MapFS{
	"index.html":             {Data: []byte("<!doctype html><html><head><script>" + theme + "</script><script type=\"module\" src=\"/assets/index-a1b2.js\"></script></head><body><div id=\"app\"></div></body></html>")},
	"assets/index-a1b2.js":   {Data: []byte("console.log('app')")},
	"assets/index-a1b2.css":  {Data: []byte("body{}")},
	"assets/plex-c3d4.woff2": {Data: []byte("wOF2")},
	"favicon.ico":            {Data: []byte("ico")},
	"robots.txt":             {Data: []byte("User-agent: *\nDisallow: /\n")},
	"assets":                 {Mode: 0o755 | 1<<31}, // a directory
}

func engine(t *testing.T, sub fstest.MapFS, has bool) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/health", func(c *gin.Context) { c.Status(http.StatusOK) })
	register(r, sub, has, testsupport.Logger())
	return r
}

func get(t *testing.T, r http.Handler, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), method, path, nil))
	return w
}

func TestServe(t *testing.T) {
	r := engine(t, built, true)
	tests := []struct {
		name, method, path string
		status             int
		contentType        string
		cache              string
		body               string
	}{
		{"the page at the root", http.MethodGet, "/", 200, "text/html; charset=utf-8", "no-store", ""},
		{"one of the page's own addresses", http.MethodGet, "/machines/DESKTOP-01", 200, "text/html; charset=utf-8", "no-store", ""},
		{"the page asked for by name", http.MethodGet, "/index.html", 200, "text/html; charset=utf-8", "no-store", ""},
		{"a script", http.MethodGet, "/assets/index-a1b2.js", 200, "text/javascript; charset=utf-8", "public, max-age=31536000, immutable", "console.log('app')"},
		{"a style sheet", http.MethodGet, "/assets/index-a1b2.css", 200, "text/css; charset=utf-8", "public, max-age=31536000, immutable", "body{}"},
		{"a font", http.MethodGet, "/assets/plex-c3d4.woff2", 200, "font/woff2", "public, max-age=31536000, immutable", "wOF2"},
		{"the icon", http.MethodGet, "/favicon.ico", 200, "image/x-icon", "no-store", "ico"},
		{"robots", http.MethodGet, "/robots.txt", 200, "text/plain; charset=utf-8", "no-store", "User-agent: *\nDisallow: /\n"},
		{"a directory is not served as one", http.MethodGet, "/assets", 200, "text/html; charset=utf-8", "no-store", ""},
		{"a climb out of the build", http.MethodGet, "/../../etc/passwd", 200, "text/html; charset=utf-8", "no-store", ""},
		{"a HEAD", http.MethodHead, "/machines", 200, "text/html; charset=utf-8", "no-store", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := get(t, r, tt.method, tt.path)
			if w.Code != tt.status {
				t.Fatalf("status = %d, want %d", w.Code, tt.status)
			}
			if got := w.Header().Get("Content-Type"); got != tt.contentType {
				t.Errorf("Content-Type = %q, want %q", got, tt.contentType)
			}
			if got := w.Header().Get("Cache-Control"); got != tt.cache {
				t.Errorf("Cache-Control = %q, want %q", got, tt.cache)
			}
			if tt.body != "" && w.Body.String() != tt.body {
				t.Errorf("body = %q, want %q", w.Body.String(), tt.body)
			}
		})
	}
}

// An address that belongs to the API answers as the API does, never with the
// page: a typo in an API path must say "no such endpoint", not hand a client
// HTML to choke on. A page whose address only begins like one of the API's
// own is still a page.
func TestAPIPathsAreNotThePage(t *testing.T) {
	r := engine(t, built, true)
	for _, tc := range []struct {
		method, path string
		page         bool
	}{
		{http.MethodGet, "/api/v1/nope", false},
		{http.MethodGet, "/api/", false},
		{http.MethodGet, "/health/deep", false},
		{http.MethodGet, "/metrics", false},
		{http.MethodGet, "/activate.ps1", false},
		{http.MethodPost, "/machines", false},
		{http.MethodGet, "/healthy-machines", true},
		{http.MethodGet, "/apis", true},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			w := get(t, r, tc.method, tc.path)
			isPage := w.Header().Get("Content-Type") == "text/html; charset=utf-8"
			if isPage != tc.page {
				t.Fatalf("%s %s = %d %s, want the page %v", tc.method, tc.path, w.Code, w.Header().Get("Content-Type"), tc.page)
			}
			if !tc.page {
				var body struct{ Code string }
				if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || w.Code != http.StatusNotFound || body.Code != "not_found" {
					t.Errorf("= %d %s, want a JSON not_found", w.Code, w.Body)
				}
			}
		})
	}
}

// A binary built without the interface still serves the API, and says "no
// such endpoint" to everything else rather than failing to start.
func TestWithoutTheInterface(t *testing.T) {
	r := engine(t, fstest.MapFS{}, false)
	if w := get(t, r, http.MethodGet, "/health"); w.Code != http.StatusOK {
		t.Fatalf("/health = %d", w.Code)
	}
	if w := get(t, r, http.MethodGet, "/"); w.Code != http.StatusNotFound {
		t.Fatalf("/ = %d, want 404", w.Code)
	}
}

// The hash is of exactly what the browser hashes: the script's text, with line
// endings as the HTML parser reads them. A script with a src has nothing to
// hash and is left out.
func TestScriptHashes(t *testing.T) {
	want := func(text string) string {
		sum := sha256.Sum256([]byte(text))
		return "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
	}
	got := scriptHashes(built, true)
	if len(got) != 1 || got[0] != want(theme) {
		t.Fatalf("hashes = %v, want [%s]", got, want(theme))
	}

	crlf := []byte("<script>\r\na()\r\n</script><SCRIPT type=module>b()</SCRIPT >")
	got = inlineScriptHashes(crlf)
	if len(got) != 2 || got[0] != want("\na()\n") || got[1] != want("b()") {
		t.Fatalf("hashes = %v", got)
	}

	if got := scriptHashes(fstest.MapFS{}, false); got != nil {
		t.Fatalf("no interface, hashes = %v", got)
	}
}
