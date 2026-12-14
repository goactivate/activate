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

package db

import (
	"errors"
	"fmt"
	"testing"
)

// The classifier is deliberately narrow: anything it does not recognise is
// fatal, so a real bug surfaces immediately instead of being retried into a
// timeout. This table is that decision written down, in the wording the SQLite
// driver actually produces.
func TestIsRetryable(t *testing.T) {
	retryable := []struct {
		name string
		err  error
	}{
		{"busy", errors.New("database is locked (5) (SQLITE_BUSY)")},
		{"busy snapshot", errors.New("database is locked (517)")},
		{"table locked", errors.New("database table is locked (6)")},
	}

	for _, tc := range retryable {
		t.Run(tc.name, func(t *testing.T) {
			if !isRetryable(tc.err) {
				t.Errorf("isRetryable(%v) = false, want true", tc.err)
			}
			// Wrapped on the way up through a service, which is the shape it
			// actually arrives in.
			if !isRetryable(fmt.Errorf("create widget: %w", tc.err)) {
				t.Errorf("isRetryable did not see through a wrap of %v", tc.err)
			}
		})
	}

	fatal := []struct {
		name string
		err  error
	}{
		{"nil", nil},
		{"syntax error", errors.New(`SQL logic error: near "SELCT": syntax error (1)`)},
		{"unique violation", errors.New("constraint failed: UNIQUE constraint failed: widgets.name (2067)")},
		{"not null", errors.New("constraint failed: NOT NULL constraint failed: widgets.name (1299)")},
		// Permissions do not change by waiting.
		{"read-only", errors.New("attempt to write a readonly database (8)")},
		// A table whose name contains "locked" is not contention. Matching is
		// on SQLite's own phrasing, not on the word alone.
		{"unrelated", errors.New("SQL logic error: no such table: locked_widgets (1)")},
	}

	for _, tc := range fatal {
		t.Run(tc.name, func(t *testing.T) {
			if isRetryable(tc.err) {
				t.Errorf("isRetryable(%v) = true, want false", tc.err)
			}
		})
	}
}
