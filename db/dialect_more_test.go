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
	"testing"

	"gorm.io/gorm"

	"github.com/goactivate/activate/db"
)

func TestOrILike(t *testing.T) {
	gdb := setup(t)

	for _, name := range []string{"Debian-13-x86_64", "Rocky-9-x86_64", "unrelated"} {
		if err := gdb.Create(&widget{Name: name}).Error; err != nil {
			t.Fatalf("insert %s: %v", name, err)
		}
	}

	var got []widget
	q := db.ILike(gdb.Model(&widget{}), "name", "debian%")
	q = db.OrILike(q, "name", "rocky%")
	if err := q.Find(&got).Error; err != nil {
		t.Fatalf("OrILike: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("matched %d rows, want 2", len(got))
	}
}

func TestLockForShare(t *testing.T) {
	gdb := setup(t)
	if err := gdb.Create(&widget{Name: "shared"}).Error; err != nil {
		t.Fatalf("insert: %v", err)
	}

	// Must leave the query alone: SQLite has no row locks and would reject
	// the clause.
	err := gdb.Transaction(func(tx *gorm.DB) error {
		var w widget
		return db.LockForShare(tx).First(&w, "name = ?", "shared").Error
	})
	if err != nil {
		t.Fatalf("LockForShare: %v", err)
	}
}

func TestNullsLastDescending(t *testing.T) {
	gdb := setup(t)

	one, two := 1, 2
	for _, w := range []widget{{Name: "a"}, {Name: "b", Slot: &one}, {Name: "c", Slot: &two}} {
		if err := gdb.Create(&w).Error; err != nil {
			t.Fatalf("insert: %v", err)
		}
	}

	var got []widget
	if err := db.NullsLast(gdb.Model(&widget{}), "slot", true).Find(&got).Error; err != nil {
		t.Fatalf("NullsLast desc: %v", err)
	}
	if got[0].Slot == nil || *got[0].Slot != 2 {
		t.Fatalf("first row = %+v, want slot 2", got[0])
	}
	if got[2].Slot != nil {
		t.Fatalf("NULL did not sort last: %+v", got)
	}
}

func TestIsForeignKeyViolation(t *testing.T) {
	if db.IsForeignKeyViolation(nil) {
		t.Error("IsForeignKeyViolation(nil) = true")
	}
	if db.IsForeignKeyViolation(gorm.ErrRecordNotFound) {
		t.Error("a not-found was reported as a foreign-key violation")
	}
	if !db.IsForeignKeyViolation(gorm.ErrForeignKeyViolated) {
		t.Error("the sentinel was not recognised")
	}
}

func TestIsDuplicateKeySentinel(t *testing.T) {
	if db.IsDuplicateKey(nil) {
		t.Error("IsDuplicateKey(nil) = true")
	}
	if !db.IsDuplicateKey(gorm.ErrDuplicatedKey) {
		t.Error("the sentinel was not recognised")
	}
}
