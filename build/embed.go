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

// Package build carries what is made at build time and compiled into the
// binary: spa/ is the web interface, which `make ui` builds from frontend/.
//
// Two things about //go:embed shape this package, and both are the kind of
// constraint found by a broken build rather than read about.
//
// The `all:` prefix is required. Without it, embed skips files beginning with
// "." or "_", so build/spa/.gitkeep is not embedded, so a clean checkout whose
// spa directory holds nothing else has nothing to embed and does not compile.
// The .gitkeep keeps the directory in git, and `all:` keeps it visible to
// embed.
//
// An embed pattern cannot contain "..", so the built interface has to live
// beside the package that embeds it. That is why Vite writes into build/spa
// rather than into a dist directory under frontend/, and why `make build` and
// `make run` build the interface before the binary: //go:embed resolves at
// compile time, and the other order serves the interface as it was at the last
// build, which on a clean checkout is no interface at all.
//
// A binary without the interface is a supported state, not an error: the API
// and the KMS port work without it, which is enough for the Go tests and for a
// quick `go run`. HasSPA reports it, and the server says so once at start.
package build

import (
	"embed"
	"io/fs"
)

//go:embed all:spa
var spaFS embed.FS

// SPA returns the built interface, rooted at its index.html.
func SPA() (fs.FS, error) {
	return fs.Sub(spaFS, "spa")
}

// HasSPA reports whether the interface was compiled in.
//
// The test is for index.html rather than for the directory, which always
// exists because .gitkeep keeps it there. It looks in the embedded tree
// directly: going through SPA would add only an error that cannot happen, as
// fs.Sub fails only on a path that is not valid, and "spa" is valid.
func HasSPA() bool {
	info, err := fs.Stat(spaFS, "spa/index.html")
	return err == nil && !info.IsDir()
}
