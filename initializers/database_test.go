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

package initializers_test

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/goactivate/activate/config"
	"github.com/goactivate/activate/initializers"
)

func TestInitDatabase(t *testing.T) {
	cfg := config.Config{
		App:      config.AppConfig{Env: config.EnvDevelopment, Version: "test", LogFormat: "text"},
		Database: config.DatabaseConfig{Name: filepath.Join(t.TempDir(), "activate.db")},
	}

	gdb, err := initializers.InitDatabase(t.Context(), cfg, testLogger())
	if err != nil {
		t.Fatalf("InitDatabase = %v", err)
	}
	pool, err := gdb.DB()
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	t.Cleanup(func() { _ = pool.Close() })

	if err := pool.Ping(); err != nil {
		t.Fatalf("ping: %v", err)
	}
	// One writer at a time regardless of pool size, so a large pool buys
	// nothing and costs file descriptors.
	if got := pool.Stats().MaxOpenConnections; got != 8 {
		t.Errorf("MaxOpenConnections = %d, want 8", got)
	}
}

// A fresh container with a volume mounted at /data must just work. SQLite will
// not create a missing directory and reports the failure as "unable to open
// database file", which says nothing about the path being wrong.
func TestInitDatabaseCreatesSQLiteDirectory(t *testing.T) {
	nested := filepath.Join(t.TempDir(), "does", "not", "exist", "activate.db")

	cfg := config.Config{
		App:      config.AppConfig{Env: config.EnvDevelopment, LogFormat: "text"},
		Database: config.DatabaseConfig{Name: nested},
	}

	gdb, err := initializers.InitDatabase(t.Context(), cfg, testLogger())
	if err != nil {
		t.Fatalf("InitDatabase = %v", err)
	}
	if pool, err := gdb.DB(); err == nil {
		t.Cleanup(func() { _ = pool.Close() })
	}
	if _, err := os.Stat(filepath.Dir(nested)); err != nil {
		t.Fatalf("the parent directory was not created: %v", err)
	}
}

// An unwritable location fails at startup, naming the directory, rather than
// leaving the server up with a database it cannot write to.
func TestInitDatabaseFailsOnUnwritableDirectory(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Skipf("cannot make the directory read-only: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })

	if os.Geteuid() == 0 {
		t.Skip("running as root; a read-only directory is not read-only")
	}

	cfg := config.Config{
		App:      config.AppConfig{LogFormat: "text"},
		Database: config.DatabaseConfig{Name: filepath.Join(dir, "sub", "activate.db")},
	}

	_, err := initializers.InitDatabase(t.Context(), cfg, testLogger())
	if err == nil {
		t.Fatal("InitDatabase succeeded against a read-only directory")
	}
	if !strings.Contains(err.Error(), dir) {
		t.Errorf("error does not name the directory: %v", err)
	}
}

// testLogger discards output: a passing test should print nothing.
func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}
