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

package db

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
	modernc "modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// The database is opened through GORM's own SQLite dialect, gorm.io/driver/sqlite,
// running over modernc.org/sqlite rather than over the mattn/go-sqlite3 it is
// usually paired with.
//
// mattn's driver is SQLite's C source built with cgo, which would put a C
// compiler in every build and the C library in the binary: no more static
// binaries cross-compiled for every platform from one machine, and no scratch
// image. modernc.org/sqlite is the same SQLite translated into Go. The dialect
// still imports mattn's package, but every build of the server sets
// CGO_ENABLED=0, and without cgo that package compiles to a stub that is never
// opened.

// driverName is the name modernc.org/sqlite registers with database/sql.
const driverName = "sqlite"

// DSN is the connection string for the database file at path: the file, and how
// every connection to it is opened.
//
// busy_timeout turns "database is locked" into a wait, journal_mode=WAL lets
// reads go on during a write, foreign_keys has to be asked for on every
// connection or SQLite enforces none of them, and synchronous=NORMAL is safe
// under WAL.
//
// _txlock=immediate makes every transaction take the write lock when it begins,
// waiting for it under busy_timeout. A transaction that took it only at its
// first write would fail outright, without waiting, if another connection had
// written since the transaction began reading.
//
// SQLite has no time type: a time is stored as text and compared as text. So
// every time is written in UTC and in the format SQLite's own date functions
// read, which makes text order the same as time order whatever zone a value
// came in with.
func DSN(path string) string {
	return path + "?" + strings.Join([]string{
		"_pragma=busy_timeout(10000)",
		"_pragma=journal_mode(WAL)",
		"_pragma=foreign_keys(1)",
		"_pragma=synchronous(NORMAL)",
		"_txlock=immediate",
		"_time_format=sqlite",
		"_timezone=UTC",
	}, "&")
}

// Dialector is the GORM dialect for the database at dsn.
func Dialector(dsn string) gorm.Dialector {
	return dialector{sqlite.Dialector{DriverName: driverName, DSN: dsn}}
}

// dialector is GORM's SQLite dialect with an error translator that knows
// modernc.org/sqlite's errors.
//
// The dialect's own translator reads the result code out of mattn's error type
// by way of its exported fields. modernc.org/sqlite keeps the code behind a
// method, so with this driver that translator would recognise nothing, and a
// duplicate key would reach the caller as an error like any other.
type dialector struct {
	sqlite.Dialector
}

// Translate turns SQLite's constraint failures into GORM's shared errors, which
// are what IsDuplicateKey and IsForeignKeyViolation look for. SQLite's own
// message is kept beside them, because it names the constraint that failed.
func (dialector) Translate(err error) error {
	var sqliteErr *modernc.Error
	if !errors.As(err, &sqliteErr) {
		return err
	}
	switch sqliteErr.Code() {
	case sqlite3.SQLITE_CONSTRAINT_UNIQUE, sqlite3.SQLITE_CONSTRAINT_PRIMARYKEY:
		return fmt.Errorf("%w: %w", gorm.ErrDuplicatedKey, err)
	case sqlite3.SQLITE_CONSTRAINT_FOREIGNKEY:
		return fmt.Errorf("%w: %w", gorm.ErrForeignKeyViolated, err)
	}
	return err
}

// Config is the GORM configuration every handle on the database is opened with,
// the server's and the tests' alike, so that a test runs its queries the way
// the server does.
func Config(logger gormlogger.Interface) *gorm.Config {
	return &gorm.Config{
		Logger: logger,

		// Without this, a duplicate key arrives as the driver's own error type
		// carrying a SQLite result code, and every caller wanting to tell a
		// conflict from a failure would need to import the driver and know the
		// codes. With it, IsDuplicateKey is a single errors.Is.
		TranslateError: true,

		// GORM otherwise wraps every single Create and Update in its own
		// transaction. Activate writes in explicit transactions where it needs
		// them — see WithTx — and the implicit ones are pure overhead, which on
		// SQLite means taking the database-wide write lock for a one-row insert.
		SkipDefaultTransaction: true,

		// Plural table names. Some words a schema reaches for are SQLite
		// keywords that cannot appear unquoted — "order" and "index" among
		// them — and the plural form sidesteps them without every model
		// needing quoting rules.
		NamingStrategy: schema.NamingStrategy{SingularTable: false},

		// Each statement is prepared once on a connection and reused there,
		// rather than parsed again on every call.
		PrepareStmt: true,

		// UTC everywhere, so a server moved between hosts does not start
		// writing timestamps in a different zone from the ones already stored.
		NowFunc: func() time.Time { return time.Now().UTC() },
	}
}
