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

package utils_test

import (
	"maps"
	"os"
	"strings"
	"testing"

	"github.com/goactivate/activate/utils"
)

func TestParseDotEnv(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  map[string]string
	}{
		{"a bare value", "A=1", map[string]string{"A": "1"}},
		{"spaces around the parts", "  A = hello world  ", map[string]string{"A": "hello world"}},
		{"export, for a shell", "export A=1", map[string]string{"A": "1"}},
		{"a key that starts with export", "exported=1", map[string]string{"exported": "1"}},
		{"an empty value", "A=", map[string]string{"A": ""}},
		{"comments and blank lines", "# settings\n\n  # indented\nA=1\n", map[string]string{"A": "1"}},
		{"a comment after a bare value", "A=1 # one", map[string]string{"A": "1"}},
		{"a # inside a bare value", "A=abc#def", map[string]string{"A": "abc#def"}},
		{"a value that begins with #", "A=#1", map[string]string{"A": "#1"}},
		{"only a comment after the =", "A= # nothing yet", map[string]string{"A": ""}},
		{"single quotes keep everything", `A='a # b \n "c"'`, map[string]string{"A": `a # b \n "c"`}},
		{"double-quote escapes", `A="a\tb\n\"c\" \\ C:\data"`, map[string]string{"A": "a\tb\n\"c\" \\ C:\\data"}},
		{"a comment after a quote", `A="x y" # z`, map[string]string{"A": "x y"}},
		{"text that is not ASCII", `A="café ☕"`, map[string]string{"A": "café ☕"}},
		{"Windows line endings", "A=1\r\nB=2\r\n", map[string]string{"A": "1", "B": "2"}},
		{"a byte-order mark", "\ufeffA=1", map[string]string{"A": "1"}},
		{"the later line wins", "A=1\nA=2", map[string]string{"A": "2"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := utils.ParseDotEnv(strings.NewReader(tc.input))
			if err != nil {
				t.Fatalf("ParseDotEnv(%q) = %v", tc.input, err)
			}
			if !maps.Equal(got, tc.want) {
				t.Errorf("ParseDotEnv(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

// A line read wrongly is a setting silently not applied, so anything outside
// the format is refused, and the error says which line.
func TestParseDotEnvRefuses(t *testing.T) {
	tests := []struct {
		name  string
		input string
		line  string
	}{
		{"no =", "A=1\n\nJUSTAWORD", "line 3"},
		{"a key that starts with a digit", "1A=x", "line 1"},
		{"a space in the key", "MY KEY=x", "line 1"},
		{"an unclosed single quote", "A='x", "line 1"},
		{"an unclosed double quote", `A="x`, "line 1"},
		{"text after the closing quote", `A="x"y`, "line 1"},
		{"a NUL byte", "A=\x00", "line 1"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := utils.ParseDotEnv(strings.NewReader(tc.input))
			if err == nil {
				t.Fatalf("ParseDotEnv(%q) succeeded, want an error", tc.input)
			}
			if !strings.Contains(err.Error(), tc.line) {
				t.Errorf("error %q does not name %s", err, tc.line)
			}
		})
	}
}

// The example file documents every setting, so it must always be a file the
// server can read.
func TestEnvExampleParses(t *testing.T) {
	f, err := os.Open("../.env.example")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()

	vars, err := utils.ParseDotEnv(f)
	if err != nil {
		t.Fatalf(".env.example: %v", err)
	}
	if _, ok := vars["DB_NAME"]; !ok {
		t.Errorf(".env.example read without DB_NAME: %v", vars)
	}
}
