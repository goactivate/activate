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

package initializers

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

func captureLogger(level slog.Level) (*slog.Logger, *bytes.Buffer) {
	var buf bytes.Buffer
	return slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: level})), &buf
}

func decodeLines(t *testing.T, buf *bytes.Buffer) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, raw := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		if raw == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(raw), &m); err != nil {
			t.Fatalf("not JSON: %q", raw)
		}
		out = append(out, m)
	}
	return out
}

// GORM's own logger writes preformatted lines to an io.Writer. Left alone it
// produces unstructured text in the middle of a JSON log stream, which is
// exactly the output nothing can parse.
func TestGormLoggerWritesStructuredJSON(t *testing.T) {
	log, buf := captureLogger(slog.LevelDebug)
	g := newGormLogger(log, time.Second, gormlogger.Error)

	g.Trace(t.Context(), time.Now().Add(-5*time.Millisecond),
		func() (string, int64) { return "SELECT 1", 1 }, errors.New("syntax error"))

	got := decodeLines(t, buf)
	if len(got) != 1 {
		t.Fatalf("got %d lines, want 1:\n%s", len(got), buf)
	}
	if got[0]["msg"] != "query failed" || got[0]["level"] != "ERROR" {
		t.Fatalf("line = %v", got[0])
	}
	if got[0]["sql"] != "SELECT 1" {
		t.Errorf("sql = %v", got[0]["sql"])
	}
	if got[0]["component"] != "gorm" {
		t.Errorf("component = %v, want gorm", got[0]["component"])
	}
}

// Every "does this already exist?" check produces a not-found, and logging them
// at error level fills the log with the successful path of ordinary requests.
func TestGormLoggerIgnoresRecordNotFound(t *testing.T) {
	log, buf := captureLogger(slog.LevelDebug)
	g := newGormLogger(log, time.Second, gormlogger.Error)

	g.Trace(t.Context(), time.Now(), func() (string, int64) { return "SELECT 1", 0 }, gorm.ErrRecordNotFound)

	for _, l := range decodeLines(t, buf) {
		if l["level"] == "ERROR" {
			t.Fatalf("ErrRecordNotFound was logged as an error: %v", l)
		}
	}
}

func TestGormLoggerWarnsOnSlowQueries(t *testing.T) {
	log, buf := captureLogger(slog.LevelDebug)
	g := newGormLogger(log, 10*time.Millisecond, gormlogger.Warn)

	g.Trace(t.Context(), time.Now().Add(-50*time.Millisecond),
		func() (string, int64) { return "SELECT slow", 1 }, nil)

	got := decodeLines(t, buf)
	if len(got) != 1 || got[0]["msg"] != "slow query" {
		t.Fatalf("lines = %v", got)
	}
	if got[0]["level"] != "WARN" {
		t.Errorf("level = %v, want WARN", got[0]["level"])
	}
	if got[0]["threshold_ms"] != float64(10) {
		t.Errorf("threshold_ms = %v, want 10", got[0]["threshold_ms"])
	}
}

func TestGormLoggerFastQueriesAreDebug(t *testing.T) {
	log, buf := captureLogger(slog.LevelDebug)
	g := newGormLogger(log, time.Second, gormlogger.Info)

	g.Trace(t.Context(), time.Now(), func() (string, int64) { return "SELECT fast", 1 }, nil)

	got := decodeLines(t, buf)
	if len(got) != 1 || got[0]["level"] != "DEBUG" {
		t.Fatalf("lines = %v, want a single DEBUG line", got)
	}
}

func TestGormLoggerSilentEmitsNothing(t *testing.T) {
	log, buf := captureLogger(slog.LevelDebug)
	g := newGormLogger(log, time.Nanosecond, gormlogger.Silent)

	g.Trace(t.Context(), time.Now().Add(-time.Second),
		func() (string, int64) { return "SELECT 1", 1 }, errors.New("boom"))

	if buf.Len() != 0 {
		t.Fatalf("silent logger wrote: %s", buf)
	}
}

func TestGormLoggerLogModeIsACopy(t *testing.T) {
	log, _ := captureLogger(slog.LevelDebug)
	g := newGormLogger(log, time.Second, gormlogger.Silent)

	loud := g.LogMode(gormlogger.Info)
	if loud == g {
		t.Fatal("LogMode returned the same instance; changing one handle would change every other")
	}
}

func TestGormLoggerInfoWarnError(t *testing.T) {
	log, buf := captureLogger(slog.LevelDebug)
	g := newGormLogger(log, time.Second, gormlogger.Info)

	g.Info(t.Context(), "info message")
	g.Warn(t.Context(), "warn message")
	g.Error(t.Context(), "error message")

	got := decodeLines(t, buf)
	if len(got) != 3 {
		t.Fatalf("got %d lines, want 3:\n%s", len(got), buf)
	}
	for i, wantLevel := range []string{"INFO", "WARN", "ERROR"} {
		if got[i]["level"] != wantLevel {
			t.Errorf("line %d level = %v, want %v", i, got[i]["level"], wantLevel)
		}
	}
}

// SQLite reports a read-only directory, a missing parent and a full disk with
// the same unhelpful text, and has been known to surface a failed allocation as
// "out of memory" — which sends anyone reading it looking in the wrong place.
func TestSQLiteOpenErrorIsActionable(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{"unable to open", errors.New("unable to open database file"), "writable"},
		{"out of memory", errors.New("out of memory"), "writable"},
		{"read-only", errors.New("attempt to write a readonly database"), "read-only"},
		{"other", errors.New("something else"), "open SQLite database"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := sqliteOpenError("/data/activate.db", tc.err)
			if err == nil {
				t.Fatal("want an error")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %q, want it to mention %q", err, tc.want)
			}
			// The path is the single most useful thing to report, and the
			// original message never contains it.
			if !strings.Contains(err.Error(), "/data/activate.db") {
				t.Errorf("error does not name the path: %q", err)
			}
			if !errors.Is(err, tc.err) {
				t.Error("the original error was not wrapped")
			}
		})
	}

	if sqliteOpenError("/x", nil) != nil {
		t.Error("sqliteOpenError(nil) should be nil")
	}
}
