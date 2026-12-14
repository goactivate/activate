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

// Package migrations owns the database schema and the order it was built in.
//
// Migrations are Go functions over a *gorm.DB rather than .sql files. The
// models are the one declaration of what a table holds, and creating a table
// from its model means the two cannot disagree on the day it is made. SQLite's
// ALTER TABLE also cannot change an existing column's type or constraints, so
// doing that means rebuilding the table; GORM's migrator does the rebuild,
// rather than every migration that touches a column spelling it out in SQL.
//
// They are applied automatically at every startup. There is deliberately no
// `activate migrate` command: a second step is a step that gets skipped, and a
// server running against a schema older than its code fails in ways that are
// much harder to diagnose than a slow first boot.
//
// Two rules, and neither has an exception:
//
//   - Never edit a migration that has shipped. It has already run somewhere,
//     and changing it means two installations that ran "the same" migration now
//     have different schemas.
//   - Declare new model columns at the end of the struct, so the order
//     AutoMigrate produces for a fresh database and the order AddColumn
//     produces for an existing one agree.
package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// tableName is where the applied-migration record lives.
const tableName = "schema_migrations"

// All returns every migration, in the order they must be applied.
//
// Appending to this slice is how the schema changes. The IDs are
// NNNN_short_description and are never renumbered.
func All() []*gormigrate.Migration {
	return []*gormigrate.Migration{
		m0001Baseline(),
	}
}

// Run applies every outstanding migration.
//
// There is no lock around it, because SQLite does not need one. Replicas of a
// server sharing one database would race to create the same tables, but a
// SQLite file belongs to the one server that opened it, and the whole run is a
// single transaction holding SQLite's database-wide write lock. Should two
// processes ever open the same file at once anyway, only one of them can write:
// the other either finds nothing left to do or fails to start, and cannot leave
// the schema half built.
func Run(gdb *gorm.DB) error {
	m := gormigrate.New(gdb, options(), All())
	if err := m.Migrate(); err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}
	return nil
}

// Pending returns the IDs of migrations that have not been applied.
//
// Logged at startup before they run, so the record of what a server changed
// about its own database exists even if the migration then fails.
func Pending(gdb *gorm.DB) ([]string, error) {
	if !gdb.Migrator().HasTable(tableName) {
		ids := make([]string, 0, len(All()))
		for _, m := range All() {
			ids = append(ids, m.ID)
		}
		return ids, nil
	}

	var applied []string
	if err := gdb.Table(tableName).Pluck("id", &applied).Error; err != nil {
		return nil, fmt.Errorf("read %s: %w", tableName, err)
	}

	seen := make(map[string]struct{}, len(applied))
	for _, id := range applied {
		seen[id] = struct{}{}
	}

	var pending []string
	for _, m := range All() {
		if _, ok := seen[m.ID]; !ok {
			pending = append(pending, m.ID)
		}
	}
	return pending, nil
}

// Rollback reverts the most recently applied migration.
//
// Exported for the test that runs every migration down and back up again. It
// is not wired to a command: rolling back a schema under a running server is
// not something to make convenient.
func Rollback(gdb *gorm.DB) error {
	m := gormigrate.New(gdb, options(), All())
	if err := m.RollbackLast(); err != nil {
		return fmt.Errorf("roll back the last migration: %w", err)
	}
	return nil
}

func options() *gormigrate.Options {
	opts := *gormigrate.DefaultOptions
	opts.TableName = tableName

	// The whole run is one transaction. SQLite's DDL is transactional, so a run
	// that fails half way leaves nothing behind, and the record of what was
	// applied cannot disagree with the schema it describes.
	opts.UseTransaction = true
	return &opts
}
