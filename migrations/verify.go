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
	"sort"
	"strings"

	"gorm.io/gorm"
)

// expectedTables is every table the running code needs.
//
// Assembled from the same lists the migrations create, so a table added to a
// migration is checked for without being written down twice — two lists that
// have to agree eventually do not.
func expectedTables() []any {
	// Append each later migration's table list here as it is added, e.g.
	//	tables = append(tables, accountTables()...)
	tables := baselineTables()
	return tables
}

// expectedColumns is every column added to a table after it was created.
//
// Only these, not every column of every model: a table this list does not cover
// was made by CreateTable from the model itself, so its columns cannot disagree
// with the model. A column added afterwards can — that is the whole failure
// this guards against — so each one is named where the migration that adds it
// declares it.
//
// Empty until a migration adds a column to an existing table. When one does,
// it declares a function returning its columns and this returns that (merged
// with any others).
func expectedColumns() map[any][]string {
	return map[any][]string{}
}

// MissingTables returns the names of tables the code expects and the database
// does not have.
func MissingTables(gdb *gorm.DB) []string {
	var missing []string
	for _, table := range expectedTables() {
		if !gdb.Migrator().HasTable(table) {
			missing = append(missing, tableNameOf(gdb, table))
		}
	}
	return missing
}

// MissingColumns returns table.column names the code expects and the database
// does not have.
//
// Reported separately from tables because the two failures read differently: a
// missing table is a migration that never ran, a missing column is usually a
// migration that ran against a model it no longer matches.
func MissingColumns(gdb *gorm.DB) []string {
	var missing []string
	for model, fields := range expectedColumns() {
		if !gdb.Migrator().HasTable(model) {
			// Already reported as a missing table, and every column in it
			// would otherwise be reported a second time.
			continue
		}
		for _, field := range fields {
			if !gdb.Migrator().HasColumn(model, field) {
				missing = append(missing, tableNameOf(gdb, model)+"."+columnNameOf(gdb, model, field))
			}
		}
	}
	sort.Strings(missing)
	return missing
}

// Verify fails when the schema is not the one the running code was built for.
//
// The migration record says what has been applied, not what it created. A
// database carried across a change to a migration that had already run there is
// therefore recorded as up to date while missing whatever the new version of
// that migration would have made — and nothing notices, because every migration
// is marked done and the connection itself is fine.
//
// What that looks like without this check is the worst version of the failure:
// the server starts, reports itself healthy, and then answers one request in
// three with a 500 from a query against a table that was never created. The
// interface fills with errors that describe the symptom on every page and the
// cause on none of them. One refusal at startup, naming the tables, is a better
// answer than a working server that cannot serve half its API.
func Verify(gdb *gorm.DB) error {
	var parts []string
	if tables := MissingTables(gdb); len(tables) > 0 {
		parts = append(parts, fmt.Sprintf("%d table(s): %s", len(tables), strings.Join(tables, ", ")))
	}
	if columns := MissingColumns(gdb); len(columns) > 0 {
		parts = append(parts, fmt.Sprintf("%d column(s): %s", len(columns), strings.Join(columns, ", ")))
	}
	if len(parts) == 0 {
		return nil
	}

	return fmt.Errorf(
		"the database is missing what this version needs — %s.\n"+
			"Every migration is recorded as applied, so this database was built by a "+
			"different version of Activate than the one running. Start the version that "+
			"created it, or recreate the database if it holds nothing worth keeping",
		strings.Join(parts, "; "))
}

// tableNameOf returns the table name GORM would use for a model.
//
// Reported rather than the Go type, because the name is what somebody will look
// for in the database and what SQLite's own errors will have called it.
func tableNameOf(gdb *gorm.DB, model any) string {
	stmt := &gorm.Statement{DB: gdb}
	if err := stmt.Parse(model); err != nil {
		return fmt.Sprintf("%T", model)
	}
	return stmt.Schema.Table
}

// columnNameOf returns the column a model's field is stored in.
//
// The lists above name Go fields, because that is what Migrator.HasColumn
// takes; what somebody reading the error needs is the column name, which the
// tag may have changed.
func columnNameOf(gdb *gorm.DB, model any, field string) string {
	stmt := &gorm.Statement{DB: gdb}
	if err := stmt.Parse(model); err != nil {
		return field
	}
	if f := stmt.Schema.LookUpField(field); f != nil {
		return f.DBName
	}
	return field
}
