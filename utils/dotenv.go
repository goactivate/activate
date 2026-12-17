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

package utils

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
)

// ParseDotEnv reads settings written in the .env format: one KEY=value to a
// line.
//
// It reads the part of the format that settings files actually use and refuses
// anything else, naming the line, rather than guessing at it, because a line
// read wrongly is a setting silently not applied:
//
//   - blank lines, and lines whose first character is #, are skipped;
//   - a line may begin with "export ", so that a shell can source the same file;
//   - a key is letters, digits and underscores, and does not begin with a digit;
//   - a value is bare; or 'single-quoted', and taken exactly as written; or
//     "double-quoted", where \n, \r, \t, \" and \\ are escapes and any other
//     backslash is kept as it is;
//   - a # starts a comment after a closing quote, and after a bare value when a
//     space or tab comes before it;
//   - when a key appears twice, the later line wins.
//
// There is no ${VAR} expansion, and no value runs on to a second line. None of
// Activate's settings needs either, and they are where .env readers most
// disagree with one another.
func ParseDotEnv(r io.Reader) (map[string]string, error) {
	vars := make(map[string]string)
	lines := bufio.NewScanner(r)
	for n := 1; lines.Scan(); n++ {
		line := lines.Text()
		if n == 1 {
			// Some Windows editors begin a UTF-8 file with a byte-order mark.
			line = strings.TrimPrefix(line, "\ufeff")
		}
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, err := parseDotEnvLine(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", n, err)
		}
		vars[key] = value
	}
	if err := lines.Err(); err != nil {
		return nil, err
	}
	return vars, nil
}

// parseDotEnvLine reads one KEY=value line, already trimmed.
func parseDotEnvLine(line string) (key, value string, err error) {
	if rest, ok := strings.CutPrefix(line, "export"); ok && rest != "" && (rest[0] == ' ' || rest[0] == '\t') {
		line = strings.TrimSpace(rest)
	}
	key, raw, ok := strings.Cut(line, "=")
	if !ok {
		return "", "", errors.New("expected KEY=value")
	}
	key = strings.TrimSpace(key)
	if !isEnvKey(key) {
		return "", "", fmt.Errorf("%q is not a variable name: use letters, digits and underscores", key)
	}
	value, err = parseDotEnvValue(raw)
	if err != nil {
		return "", "", fmt.Errorf("%s: %w", key, err)
	}
	// The environment is a list of NUL-terminated strings, so a NUL could
	// never be set, only cut short.
	if strings.ContainsRune(value, 0) {
		return "", "", fmt.Errorf("%s: a value cannot contain a NUL byte", key)
	}
	return key, value, nil
}

// parseDotEnvValue reads what follows the = of a line.
func parseDotEnvValue(raw string) (string, error) {
	value := strings.TrimLeft(raw, " \t")
	switch {
	case value == "":
		return "", nil
	case value[0] == '#' && len(value) < len(raw):
		// Nothing but a comment after the =, so the value is empty.
		return "", nil
	case value[0] == '\'':
		end := strings.IndexByte(value[1:], '\'')
		if end < 0 {
			return "", errors.New("the single quote is not closed")
		}
		if err := afterQuote(value[2+end:]); err != nil {
			return "", err
		}
		return value[1 : 1+end], nil
	case value[0] == '"':
		return parseDoubleQuoted(value)
	}

	for i := 1; i < len(value); i++ {
		if value[i] == '#' && (value[i-1] == ' ' || value[i-1] == '\t') {
			value = value[:i]
			break
		}
	}
	return strings.TrimSpace(value), nil
}

// parseDoubleQuoted reads a value that begins with a double quote. It goes byte
// by byte, which is safe in UTF-8: the bytes it acts on, the quote and the
// backslash, never occur inside a longer character.
func parseDoubleQuoted(value string) (string, error) {
	var b strings.Builder
	for i := 1; i < len(value); i++ {
		c := value[i]
		switch {
		case c == '"':
			if err := afterQuote(value[i+1:]); err != nil {
				return "", err
			}
			return b.String(), nil
		case c == '\\' && i+1 < len(value):
			i++
			switch value[i] {
			case 'n':
				b.WriteByte('\n')
			case 'r':
				b.WriteByte('\r')
			case 't':
				b.WriteByte('\t')
			case '"', '\\':
				b.WriteByte(value[i])
			default:
				b.WriteByte('\\')
				b.WriteByte(value[i])
			}
		default:
			b.WriteByte(c)
		}
	}
	return "", errors.New("the double quote is not closed")
}

// afterQuote checks what follows a closing quote: nothing, or a comment.
func afterQuote(rest string) error {
	rest = strings.TrimSpace(rest)
	if rest == "" || strings.HasPrefix(rest, "#") {
		return nil
	}
	return fmt.Errorf("unexpected %q after the closing quote", rest)
}

// isEnvKey reports whether s is a name a shell would accept for a variable.
func isEnvKey(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '_', 'A' <= c && c <= 'Z', 'a' <= c && c <= 'z':
		case '0' <= c && c <= '9' && i > 0:
		default:
			return false
		}
	}
	return true
}
