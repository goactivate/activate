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

package initializers

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/goactivate/activate/config"
	"github.com/goactivate/activate/db"
)

// The connection pool is sized here, not configured: the right numbers follow
// from how SQLite works rather than from where it is deployed.
//
// SQLite allows one writer at a time regardless of how many connections are
// open, so a large pool buys nothing and costs file descriptors. Eight leaves
// room for the readers WAL lets run alongside the writer, and keeps the number
// of connections that can be sitting in busy_timeout small enough to reason
// about.
//
// Idle connections are kept, all of them, and never expire. Recycling
// connections is for a server at the other end of a network, behind load
// balancers and failovers; a SQLite connection is a file handle in this
// process, and closing one only means reopening the file and running the
// pragmas again for the next request.
const (
	maxOpenConns = 8
	maxIdleConns = maxOpenConns
)

// InitDatabase opens the SQLite database, checks that it answers, and returns
// a handle ready for migrations.
//
// It does not retry. SQLite fails for local reasons — a bad path, a read-only
// directory, a full disk — and none of them get better by waiting. Retrying
// would turn an immediate, fixable error into a pause before the same message.
func InitDatabase(ctx context.Context, cfg config.Config, log *slog.Logger) (*gorm.DB, error) {
	gormCfg := db.Config(newGormLogger(log, cfg.Database.SlowQueryThreshold, gormlogger.Warn))

	if err := ensureSQLiteDir(cfg.Database.Name); err != nil {
		return nil, err
	}

	log.Info("opening database", "path", absPath(cfg.Database.Name))

	gdb, err := gorm.Open(db.Dialector(db.DSN(cfg.Database.Name)), gormCfg)
	if err != nil {
		return nil, sqliteOpenError(cfg.Database.Name, err)
	}

	pool, err := gdb.DB()
	if err != nil {
		return nil, fmt.Errorf("obtain connection pool: %w", err)
	}
	pool.SetMaxOpenConns(maxOpenConns)
	pool.SetMaxIdleConns(maxIdleConns)

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.PingContext(pingCtx); err != nil {
		return nil, sqliteOpenError(cfg.Database.Name, err)
	}

	log.Info("database ready")
	return gdb, nil
}

// ensureSQLiteDir creates the directory holding the database file.
//
// SQLite will not create a missing directory and reports the failure as
// "unable to open database file", which says nothing about the path being
// wrong. Creating it here means the common case — a fresh container with a
// volume mounted at /data — just works.
func ensureSQLiteDir(path string) error {
	dir := filepath.Dir(path)
	if dir == "." || dir == "" {
		return nil
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return fmt.Errorf("create database directory %s: %w", dir, err)
	}
	return nil
}

// sqliteOpenError rewrites SQLite's open failures into something actionable.
//
// SQLite reports a read-only directory, a missing parent and a full disk with
// the same unhelpful text, and the driver has been known to surface a failed
// allocation as "out of memory" — which sends anyone reading it looking in
// entirely the wrong place.
func sqliteOpenError(path string, err error) error {
	if err == nil {
		return nil
	}
	abs := absPath(path)
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "unable to open"), strings.Contains(msg, "out of memory"):
		return fmt.Errorf("open SQLite database at %s: %w "+
			"(check the directory exists and is writable by the user running activate)", abs, err)
	case strings.Contains(msg, "readonly"), strings.Contains(msg, "read-only"):
		return fmt.Errorf("SQLite database at %s is read-only: %w", abs, err)
	}
	return fmt.Errorf("open SQLite database at %s: %w", abs, err)
}

// absPath returns path as an absolute path, for messages.
//
// The default DB_NAME is a bare filename, resolved against whatever the
// working directory happens to be, so "activate.db" on its own does not say
// which file the server opened.
func absPath(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	return abs
}

// ErrNoDatabase is returned by helpers given a nil handle.
var ErrNoDatabase = errors.New("no database handle")
