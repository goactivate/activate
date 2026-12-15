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

package migrations_test

import (
	"strings"
	"testing"

	"github.com/goactivate/activate/migrations"
	"github.com/goactivate/activate/testsupport"
)

// TestUpDownUp runs every migration forward, all the way back, and forward
// again. A Rollback that does not undo its Migrate fails here rather than on
// the day somebody needs it.
func TestUpDownUp(t *testing.T) {
	gdb := testsupport.OpenDB(t)

	if err := migrations.Run(gdb); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := migrations.Verify(gdb); err != nil {
		t.Fatalf("verify after migrate: %v", err)
	}
	if pending, err := migrations.Pending(gdb); err != nil || len(pending) != 0 {
		t.Fatalf("pending after migrate = %v, %v", pending, err)
	}

	for range migrations.All() {
		if err := migrations.Rollback(gdb); err != nil {
			t.Fatalf("rollback: %v", err)
		}
	}
	// Every migration was undone, so every one is pending again, and nothing
	// the migrations made is left behind but the record of which have run.
	if pending, err := migrations.Pending(gdb); err != nil || len(pending) != len(migrations.All()) {
		t.Fatalf("pending after rolling back = %v, %v; want all %d", pending, err, len(migrations.All()))
	}
	var left []string
	if err := gdb.Raw("SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite%' AND name <> ?",
		"schema_migrations").Scan(&left).Error; err != nil {
		t.Fatal(err)
	}
	if len(left) != 0 {
		t.Fatalf("rolling everything back left tables behind: %v", left)
	}

	if err := migrations.Run(gdb); err != nil {
		t.Fatalf("migrate again: %v", err)
	}
	if err := migrations.Verify(gdb); err != nil {
		t.Fatalf("verify after re-migrate: %v", err)
	}
}

// SQLite reads a double-quoted word as a column name, and only when no column
// has that name does it fall back to reading it as text. GORM writes a string
// default from a model tag that way, so a schema with one in it depends on
// that fallback, which a stricter SQLite turns off.
func TestSchemaHasNoDoubleQuotedText(t *testing.T) {
	gdb := testsupport.OpenDB(t)
	if err := migrations.Run(gdb); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	var ddl []string
	if err := gdb.Raw("SELECT sql FROM sqlite_master WHERE sql IS NOT NULL").Scan(&ddl).Error; err != nil {
		t.Fatal(err)
	}
	for _, sql := range ddl {
		if strings.Contains(sql, `"`) {
			t.Errorf("double-quoted text in the schema: %s", sql)
		}
	}
}
