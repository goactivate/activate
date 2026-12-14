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
	"errors"
	"strings"
	"testing"

	"gorm.io/gorm"

	"github.com/goactivate/activate/db"
	"github.com/goactivate/activate/testsupport"
)

// widget is a throwaway model. The db package is about SQLite's behaviour, not
// about Activate's schema, so it must not depend on models — which would make
// this test fail for reasons that have nothing to do with what it checks.
type widget struct {
	ID   uint64 `gorm:"column:id;primaryKey;autoIncrement"`
	Name string `gorm:"column:name;size:100;uniqueIndex"`
	Slot *int   `gorm:"column:slot"`
}

func (widget) TableName() string { return "widgets" }

func setup(t *testing.T) *gorm.DB {
	t.Helper()
	gdb := testsupport.OpenDB(t)
	if err := gdb.AutoMigrate(&widget{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return gdb
}

func TestIsNotFound(t *testing.T) {
	gdb := setup(t)

	var w widget
	err := gdb.First(&w, 99999).Error
	if !db.IsNotFound(err) {
		t.Fatalf("IsNotFound(%v) = false, want true", err)
	}
	if db.IsNotFound(nil) {
		t.Error("IsNotFound(nil) = true, want false")
	}
	if db.IsNotFound(errors.New("something else")) {
		t.Error("IsNotFound of an unrelated error = true, want false")
	}
}

// TestIsDuplicateKey is the reason gorm.Config.TranslateError is set. Without
// it this is the driver's own error type, which the API cannot tell from a
// server error without importing the driver.
func TestIsDuplicateKey(t *testing.T) {
	gdb := setup(t)

	if err := gdb.Create(&widget{Name: "same"}).Error; err != nil {
		t.Fatalf("first insert: %v", err)
	}
	err := gdb.Create(&widget{Name: "same"}).Error
	if err == nil {
		t.Fatal("second insert of a duplicate name succeeded; the unique index is not in effect")
	}
	if !db.IsDuplicateKey(err) {
		t.Fatalf("IsDuplicateKey(%v) = false, want true", err)
	}
}

func TestILikeIsCaseInsensitive(t *testing.T) {
	gdb := setup(t)

	if err := gdb.Create(&widget{Name: "Debian-13-x86_64"}).Error; err != nil {
		t.Fatalf("insert: %v", err)
	}

	// Lower-cased pattern against a mixed-case value. SQLite's LIKE ignores
	// ASCII case unless PRAGMA case_sensitive_like is on, so anything that
	// turned it on fails here rather than as a search that quietly finds
	// nothing.
	var found []widget
	if err := db.ILike(gdb, "name", "debian%").Find(&found).Error; err != nil {
		t.Fatalf("ILike: %v", err)
	}
	if len(found) != 1 {
		t.Fatalf("ILike matched %d rows, want 1", len(found))
	}
}

// TestNullsLast pins the case that differs from SQLite's default, which sorts
// NULLs first when ascending. Without the helper, a list ordered by an
// optional column leads with every row that has no value.
func TestNullsLast(t *testing.T) {
	gdb := setup(t)

	two := 2
	one := 1
	for _, w := range []widget{
		{Name: "null-slot"},
		{Name: "slot-two", Slot: &two},
		{Name: "slot-one", Slot: &one},
	} {
		if err := gdb.Create(&w).Error; err != nil {
			t.Fatalf("insert %s: %v", w.Name, err)
		}
	}

	var got []widget
	if err := db.NullsLast(gdb.Model(&widget{}), "slot", false).Find(&got).Error; err != nil {
		t.Fatalf("NullsLast: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("got %d rows, want 3", len(got))
	}
	if got[2].Slot != nil {
		t.Fatalf("the NULL slot sorted to position %d, want last", indexOfNull(got))
	}
	if got[0].Slot == nil || *got[0].Slot != 1 {
		t.Fatalf("first row = %+v, want slot 1", got[0])
	}
}

func indexOfNull(ws []widget) int {
	for i, w := range ws {
		if w.Slot == nil {
			return i
		}
	}
	return -1
}

// TestLockForUpdate checks that the helper leaves the query alone. SQLite has
// no row locks and rejects FOR UPDATE as a syntax error, so a helper that
// emitted it would break every query it was applied to.
func TestLockForUpdate(t *testing.T) {
	gdb := setup(t)
	if err := gdb.Create(&widget{Name: "locked"}).Error; err != nil {
		t.Fatalf("insert: %v", err)
	}

	err := gdb.Transaction(func(tx *gorm.DB) error {
		var w widget
		return db.LockForUpdate(tx).First(&w, "name = ?", "locked").Error
	})
	if err != nil {
		t.Fatalf("LockForUpdate: %v", err)
	}
}

func TestWithTxCommitsAndRollsBack(t *testing.T) {
	gdb := setup(t)
	ctx := t.Context()

	if err := db.WithTx(ctx, gdb, 0, func(tx *gorm.DB) error {
		return tx.Create(&widget{Name: "committed"}).Error
	}); err != nil {
		t.Fatalf("WithTx: %v", err)
	}

	sentinel := errors.New("roll this back")
	err := db.WithTx(ctx, gdb, 0, func(tx *gorm.DB) error {
		if err := tx.Create(&widget{Name: "rolled-back"}).Error; err != nil {
			return err
		}
		return sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("WithTx returned %v, want the sentinel unwrapped", err)
	}

	var count int64
	gdb.Model(&widget{}).Where("name = ?", "rolled-back").Count(&count)
	if count != 0 {
		t.Fatalf("the failed transaction left %d rows behind", count)
	}

	gdb.Model(&widget{}).Where("name = ?", "committed").Count(&count)
	if count != 1 {
		t.Fatalf("the successful transaction committed %d rows, want 1", count)
	}
}

// A non-retryable error must be returned immediately, not retried into a delay.
// The retry classifier is deliberately narrow for this reason: anything it does
// not recognise is fatal, so a real bug surfaces at once.
func TestWithTxDoesNotRetryFatalErrors(t *testing.T) {
	gdb := setup(t)

	attempts := 0
	sentinel := errors.New("not retryable")
	err := db.WithTx(t.Context(), gdb, 5, func(*gorm.DB) error {
		attempts++
		return sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("WithTx = %v, want the sentinel", err)
	}
	if attempts != 1 {
		t.Fatalf("fn ran %d times, want 1", attempts)
	}
}

func TestWithTxHonoursContextCancellation(t *testing.T) {
	gdb := setup(t)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := db.WithTx(ctx, gdb, 2, func(*gorm.DB) error { return nil })
	if err == nil || !strings.Contains(err.Error(), "context canceled") {
		t.Fatalf("WithTx with a cancelled context = %v, want a cancellation error", err)
	}
}
