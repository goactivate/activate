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

package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"

	"github.com/goactivate/activate/models"
)

// baselineTables is every table in the initial schema, in dependency order.
//
// Order matters because foreign keys are created with the table that holds
// them: a table cannot reference one that does not exist yet.
func baselineTables() []any {
	return []any{
		&models.Settings{},
		&models.Machine{},
		&models.MachineProduct{},
		&models.Request{},
	}
}

// m0001Baseline creates the initial schema.
//
// Until the first release this migration may be edited freely. From the first
// tag onwards it has run somewhere and is frozen: every later change is a new
// NNNN_short_description.go appended to All().
func m0001Baseline() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "0001_baseline",

		Migrate: func(tx *gorm.DB) error {
			for _, table := range baselineTables() {
				// Skipped rather than failed, so this is safe to re-run against
				// a database where a previous attempt got part way.
				if tx.Migrator().HasTable(table) {
					continue
				}
				if err := tx.Migrator().CreateTable(table); err != nil {
					return fmt.Errorf("create table for %T: %w", table, err)
				}
			}
			return nil
		},

		Rollback: func(tx *gorm.DB) error {
			// Reverse order, so a table is dropped before whatever it points at.
			tables := baselineTables()
			for i := len(tables) - 1; i >= 0; i-- {
				if !tx.Migrator().HasTable(tables[i]) {
					continue
				}
				if err := tx.Migrator().DropTable(tables[i]); err != nil {
					return fmt.Errorf("drop table for %T: %w", tables[i], err)
				}
			}
			return nil
		},
	}
}
