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

package db_test

import (
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/goactivate/activate/db"
	"github.com/goactivate/activate/testsupport"
)

// Every option is there for a reason that fails quietly without it. Losing
// foreign_keys in particular does not break anything visibly: SQLite simply
// stops enforcing every foreign key in the schema.
func TestDSN(t *testing.T) {
	dsn := db.DSN("/data/activate.db")

	if !strings.HasPrefix(dsn, "/data/activate.db?") {
		t.Fatalf("DSN() = %q, want it to start with the path", dsn)
	}
	for _, option := range []string{
		"_pragma=busy_timeout(10000)",
		"_pragma=journal_mode(WAL)",
		"_pragma=foreign_keys(1)",
		"_pragma=synchronous(NORMAL)",
		"_txlock=immediate",
		"_time_format=sqlite",
		"_timezone=UTC",
	} {
		t.Run(option, func(t *testing.T) {
			if !strings.Contains(dsn, option) {
				t.Errorf("DSN() = %q, want it to set %s", dsn, option)
			}
		})
	}
}

// shelves and books are throwaway tables with one of each kind of constraint.
func constraintTables(t *testing.T) *gorm.DB {
	t.Helper()
	gdb := testsupport.OpenDB(t)
	for _, ddl := range []string{
		"CREATE TABLE shelves (id INTEGER PRIMARY KEY)",
		"CREATE TABLE books (id INTEGER PRIMARY KEY, shelf_id INTEGER NOT NULL REFERENCES shelves (id), title TEXT UNIQUE)",
		"INSERT INTO shelves (id) VALUES (1)",
		"INSERT INTO books (id, shelf_id, title) VALUES (1, 1, 'first')",
	} {
		if err := gdb.Exec(ddl).Error; err != nil {
			t.Fatalf("%s: %v", ddl, err)
		}
	}
	return gdb
}

// The dialect's own translator cannot read modernc.org/sqlite's errors, so this
// is what keeps a conflict from being reported as a server failure.
func TestConstraintFailuresAreTranslated(t *testing.T) {
	tests := []struct {
		name      string
		sql       string
		duplicate bool
		foreign   bool
	}{
		{"a primary key taken", "INSERT INTO shelves (id) VALUES (1)", true, false},
		{"a unique value taken", "INSERT INTO books (id, shelf_id, title) VALUES (2, 1, 'first')", true, false},
		{"a reference to nothing", "INSERT INTO books (id, shelf_id, title) VALUES (2, 99, 'second')", false, true},
		{"a delete that would orphan a row", "DELETE FROM shelves WHERE id = 1", false, true},
		{"a missing value", "INSERT INTO books (id, title) VALUES (2, 'second')", false, false},
		{"no such table", "INSERT INTO nowhere (id) VALUES (1)", false, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := constraintTables(t).Exec(tc.sql).Error
			if err == nil {
				t.Fatal("the statement succeeded; want it to fail")
			}
			if got := db.IsDuplicateKey(err); got != tc.duplicate {
				t.Errorf("IsDuplicateKey(%v) = %v, want %v", err, got, tc.duplicate)
			}
			if got := db.IsForeignKeyViolation(err); got != tc.foreign {
				t.Errorf("IsForeignKeyViolation(%v) = %v, want %v", err, got, tc.foreign)
			}
			// SQLite's message names the constraint, which a log needs.
			if (tc.duplicate || tc.foreign) && !strings.Contains(err.Error(), "constraint failed") {
				t.Errorf("error %q lost SQLite's own message", err)
			}
		})
	}
}

// SQLite compares times as text, so they must be stored in one zone for text
// order to be time order, and in a format its date functions read.
func TestTimesAreStoredInUTC(t *testing.T) {
	gdb := testsupport.OpenDB(t)
	if err := gdb.Exec("CREATE TABLE stamps (id INTEGER PRIMARY KEY, at DATETIME NOT NULL)").Error; err != nil {
		t.Fatal(err)
	}

	// The second is the later time, but its wall clock in its own zone reads
	// earlier than the first's: stored as given, the two would sort wrongly.
	first := time.Date(2026, 12, 17, 8, 37, 27, 500_000_000, time.FixedZone("EST", -5*3600))
	second := time.Date(2026, 12, 17, 4, 0, 0, 0, time.FixedZone("HST", -10*3600))
	for id, at := range []time.Time{first, second} {
		if err := gdb.Exec("INSERT INTO stamps (id, at) VALUES (?, ?)", id+1, at).Error; err != nil {
			t.Fatal(err)
		}
	}

	var stored, sqliteReads string
	if err := gdb.Raw("SELECT CAST(at AS TEXT), datetime(at) FROM stamps WHERE id = 1").Row().Scan(&stored, &sqliteReads); err != nil {
		t.Fatal(err)
	}
	if want := "2026-12-17 13:37:27.5+00:00"; stored != want {
		t.Errorf("stored %q, want %q", stored, want)
	}
	if want := "2026-12-17 13:37:27"; sqliteReads != want {
		t.Errorf("SQLite's datetime() read %q, want %q", sqliteReads, want)
	}

	var back time.Time
	if err := gdb.Raw("SELECT at FROM stamps WHERE id = 1").Row().Scan(&back); err != nil {
		t.Fatal(err)
	}
	if !back.Equal(first) {
		t.Errorf("read back %v, want %v", back, first)
	}

	var order []int
	if err := gdb.Raw("SELECT id FROM stamps ORDER BY at").Scan(&order).Error; err != nil {
		t.Fatal(err)
	}
	if len(order) != 2 || order[0] != 1 || order[1] != 2 {
		t.Errorf("ORDER BY at = %v, want [1 2]", order)
	}

	var later int
	if err := gdb.Raw("SELECT id FROM stamps WHERE at > ?", first).Scan(&later).Error; err != nil {
		t.Fatal(err)
	}
	if later != 2 {
		t.Errorf("the row after the first is %d, want 2", later)
	}
}
