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
	"io/fs"
	"regexp"
	"strings"
)

// inlineScript is a script element and its text. The page is our own build
// output, not arbitrary HTML, so a pattern is enough to read it.
var inlineScript = regexp.MustCompile(`(?is)<script\b([^>]*)>(.*?)</script\s*>`)

var hasSrc = regexp.MustCompile(`(?i)\bsrc\s*=`)

// ScriptHashes returns the Content-Security-Policy hashes of the inline
// scripts in the built page, so the policy can allow exactly those and no
// other. They are worked out from the page compiled into this binary, so
// editing the script needs no change here. None when no page was compiled in.
func ScriptHashes() []string {
	return scriptHashes(compiled())
}

// scriptHashes is ScriptHashes with the build given, for the reason register is
// RegisterRoutes with it.
func scriptHashes(sub fs.FS, built bool) []string {
	if !built {
		return nil
	}
	data, err := fs.ReadFile(sub, page)
	if err != nil {
		return nil
	}
	return inlineScriptHashes(data)
}

// newlines is how an HTML parser reads line endings before anything else: CRLF
// and a lone CR are LF. The browser hashes the script after that, so this does
// too.
var newlines = strings.NewReplacer("\r\n", "\n", "\r", "\n")

// inlineScriptHashes hashes the text of each script element without a src, as
// the browser will: every character between the tags, with line endings as the
// parser reads them.
func inlineScriptHashes(page []byte) []string {
	var out []string
	for _, m := range inlineScript.FindAllSubmatch(page, -1) {
		if hasSrc.Match(m[1]) {
			continue
		}
		sum := sha256.Sum256([]byte(newlines.Replace(string(m[2]))))
		out = append(out, "'sha256-"+base64.StdEncoding.EncodeToString(sum[:])+"'")
	}
	return out
}
