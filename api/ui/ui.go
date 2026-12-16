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

// Package ui serves the web interface: the single-page application Vite builds
// into build/spa, compiled into the binary.
//
// There is no sign-in. Activate runs inside a network, and anyone who can open
// its pages can already reach its KMS port; what the server guards against is
// another website making a visitor's browser change something here, which the
// API refuses (middlewares.CrossOrigin).
package ui

import (
	"io/fs"
	"log/slog"
	"net/http"
	"path"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/goactivate/activate/apierr"
	"github.com/goactivate/activate/build"
	"github.com/goactivate/activate/middlewares/response"
)

// page is the application's one page, as Vite writes it.
const page = "index.html"

// The paths that must 404 as JSON rather than fall through to the page.
//
// Without this, a typo in an API path returns 200 and a page of HTML, and the
// client reports "unexpected token < in JSON", which sends whoever is debugging
// it looking at their parser instead of at their URL.
//
// The two lists differ in how they match, and the distinction is load-bearing.
// apiPrefixes end in "/" and own their whole subtree. apiRoots are bare names,
// and matching those by prefix would swallow any page whose address merely
// starts with the same letters: "/healthy-machines" is not "/health".
var (
	apiPrefixes = []string{"/api/"}
	apiRoots    = []string{"/health", "/metrics", "/activate.ps1"}
)

// RegisterRoutes mounts the interface. Call it last: it claims every path no
// other route has.
func RegisterRoutes(r *gin.Engine, log *slog.Logger) {
	sub, built := compiled()
	register(r, sub, built, log)
}

// compiled is the interface compiled into this binary, and whether there is
// one: a binary built before the interface embeds its directory with nothing
// in it but the .gitkeep.
func compiled() (fs.FS, bool) {
	sub, err := build.SPA()
	return sub, err == nil && build.HasSPA()
}

// register is RegisterRoutes with the build given rather than read from the
// binary. A binary is compiled either with an interface or without one, so the
// tests reach both through this, whichever this binary is.
func register(r *gin.Engine, sub fs.FS, built bool, log *slog.Logger) {
	if !built {
		log.Warn("web interface not compiled in; serving the API and the KMS port only",
			"hint", "run `make build`, which builds the interface before the binary")
		r.NoRoute(jsonNotFound)
		return
	}

	// Browsers ask for these at the root whatever the page says, so they get
	// real routes rather than the fallback.
	r.GET("/favicon.ico", func(c *gin.Context) { serveFile(c, sub, "favicon.ico") })
	r.GET("/robots.txt", func(c *gin.Context) { serveFile(c, sub, "robots.txt") })

	r.NoRoute(func(c *gin.Context) { serve(c, sub) })
}

// serve answers a path with a file of the build when there is one, and
// otherwise with the page.
//
// The fallback is what makes the page's own addresses work: a browser asked to
// open /machines/DESKTOP-01 directly requests that path from the server, which
// has no such file, and must answer with the page so its router can take over.
func serve(c *gin.Context, sub fs.FS) {
	p := c.Request.URL.Path
	if isAPIPath(p) {
		jsonNotFound(c)
		return
	}
	if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
		jsonNotFound(c)
		return
	}

	// Cleaned as a rooted path, the name has no ".." left in it to climb out
	// of the build with: Clean drops a ".." at the root rather than keep it.
	// fs.FS refuses such a name besides (fs.ValidPath).
	name := strings.TrimPrefix(path.Clean("/"+p), "/")
	if name != "" && name != page {
		if info, err := fs.Stat(sub, name); err == nil && !info.IsDir() {
			serveFile(c, sub, name)
			return
		}
	}
	serveFile(c, sub, page)
}

func isAPIPath(p string) bool {
	for _, prefix := range apiPrefixes {
		if strings.HasPrefix(p, prefix) {
			return true
		}
	}
	for _, root := range apiRoots {
		if p == root || strings.HasPrefix(p, root+"/") {
			return true
		}
	}
	return false
}

func jsonNotFound(c *gin.Context) {
	response.Fail(c, apierr.NotFound("no such endpoint"))
}

func serveFile(c *gin.Context, sub fs.FS, name string) {
	data, err := fs.ReadFile(sub, name)
	if err != nil {
		jsonNotFound(c)
		return
	}

	// Vite names everything under assets/ by its contents, so those names
	// change whenever their contents do and can be kept for good. The page
	// must not be kept at all: it is the file that names the current assets,
	// and a stale copy points a browser at files the server no longer has.
	if strings.HasPrefix(name, "assets/") {
		c.Header("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		c.Header("Cache-Control", "no-store")
	}
	c.Data(http.StatusOK, contentType(name), data)
}

// contentType maps an extension to a MIME type explicitly.
//
// http.DetectContentType is not usable here: it sniffs content, and for
// JavaScript and CSS it returns text/plain. With X-Content-Type-Options set to
// nosniff, which the security headers do set, a browser refuses to run or apply
// either, and the page loads blank with no error anyone can act on.
func contentType(name string) string {
	switch strings.ToLower(path.Ext(name)) {
	case ".html":
		return "text/html; charset=utf-8"
	case ".js", ".mjs":
		return "text/javascript; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".json", ".map":
		return "application/json; charset=utf-8"
	case ".svg":
		return "image/svg+xml"
	case ".png":
		return "image/png"
	case ".ico":
		return "image/x-icon"
	case ".woff2":
		return "font/woff2"
	case ".woff":
		return "font/woff"
	case ".webmanifest":
		return "application/manifest+json"
	case ".txt":
		return "text/plain; charset=utf-8"
	default:
		return "application/octet-stream"
	}
}
