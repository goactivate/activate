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
	"context"
	"path/filepath"
	"testing"

	"gorm.io/gorm"

	"github.com/goactivate/activate/db"
	"github.com/goactivate/activate/testsupport"
)

// The copy is a database of its own that SQLite opens as it is, with what was
// written before it was taken.
func TestBackupIsADatabaseOfItsOwn(t *testing.T) {
	gdb := testsupport.OpenDB(t)
	ctx := context.Background()
	if err := gdb.Exec("CREATE TABLE notes (body TEXT NOT NULL)").Error; err != nil {
		t.Fatal(err)
	}
	if err := gdb.Exec("INSERT INTO notes (body) VALUES (?)", "kept").Error; err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(t.TempDir(), "copy.db")
	if err := db.Backup(ctx, gdb, path); err != nil {
		t.Fatal(err)
	}

	copied, err := gorm.Open(db.Dialector(db.DSN(path)), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if pool, err := copied.DB(); err == nil {
			_ = pool.Close()
		}
	})
	var body string
	if err := copied.Raw("SELECT body FROM notes").Scan(&body).Error; err != nil || body != "kept" {
		t.Fatalf("the copy holds %q, %v", body, err)
	}

	// SQLite will not write a copy over a file that holds something.
	if err := db.Backup(ctx, gdb, path); err == nil {
		t.Error("a second copy was written over the first")
	}
}
