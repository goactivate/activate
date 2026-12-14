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

package testsupport_test

import (
	"testing"

	"github.com/goactivate/activate/testsupport"
)

type row struct {
	ID   uint64 `gorm:"column:id;primaryKey;autoIncrement"`
	Name string `gorm:"column:name;size:50"`
}

func (row) TableName() string { return "rows" }

func TestOpenDBIsUsable(t *testing.T) {
	gdb := testsupport.OpenDB(t)

	if err := gdb.AutoMigrate(&row{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := gdb.Create(&row{Name: "x"}).Error; err != nil {
		t.Fatalf("insert: %v", err)
	}

	var count int64
	if err := gdb.Model(&row{}).Count(&count).Error; err != nil {
		t.Fatalf("count: %v", err)
	}
	if count != 1 {
		t.Fatalf("count = %d, want 1", count)
	}
}

// Each test gets its own database. Sharing one would make a test's result
// depend on which others ran first, which is the failure that is hardest to
// reproduce and easiest to introduce.
func TestOpenDBIsIsolatedPerTest(t *testing.T) {
	first := testsupport.OpenDB(t)
	if err := first.AutoMigrate(&row{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := first.Create(&row{Name: "only in the first"}).Error; err != nil {
		t.Fatalf("insert: %v", err)
	}

	second := testsupport.OpenDB(t)
	if second.Migrator().HasTable(&row{}) {
		t.Fatal("a second handle saw the first one's schema")
	}
}

func TestLoggerDiscards(t *testing.T) {
	// Constructing components in a test that is not asserting on output must
	// not print anything.
	testsupport.Logger().Info("this must not appear in the test output")
}
