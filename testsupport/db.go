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

// Package testsupport builds the things a test needs that are awkward to
// construct inline — chiefly a real database.
//
// It is a normal package rather than a _test one, because several test packages
// share it and Go will not let a _test package be imported.
package testsupport

import (
	"log/slog"
	"path/filepath"
	"testing"

	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/goactivate/activate/db"
)

// OpenDB returns a database handle configured exactly as production is: the same
// dialect, connection options and GORM settings, from package db.
//
// "Exactly" is the point. A test running against a handle with different
// settings — no error translation, implicit transactions, a different naming
// strategy — tests something the server never does, and the differences it
// misses are the ones that matter.
//
// Every call gets a fresh SQLite database of its own, never shared, so no test
// can see another's rows and none has to clean up after itself. It needs
// nothing installed, which is what lets `go test ./...` run anywhere Go does.
func OpenDB(t *testing.T) *gorm.DB {
	t.Helper()

	// Silent by default: a passing test should print nothing. Raise it by hand
	// when a query is what you are trying to see.
	cfg := db.Config(gormlogger.Default.LogMode(gormlogger.Silent))

	// A file in the test's own temporary directory rather than :memory:.
	// An in-memory database is per-connection unless shared, and the pool
	// opens more than one, so half the queries would run against an empty
	// database. t.TempDir is removed for us when the test ends.
	path := filepath.Join(t.TempDir(), "test.db")
	gdb, err := gorm.Open(db.Dialector(db.DSN(path)), cfg)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}

	pool, err := gdb.DB()
	if err != nil {
		t.Fatalf("obtain connection pool: %v", err)
	}
	t.Cleanup(func() { _ = pool.Close() })

	return gdb
}

// Logger returns a logger that discards everything, for constructing components
// that require one in a test that is not asserting on output.
func Logger() *slog.Logger {
	return slog.New(slog.NewTextHandler(discard{}, nil))
}

type discard struct{}

func (discard) Write(p []byte) (int, error) { return len(p), nil }
