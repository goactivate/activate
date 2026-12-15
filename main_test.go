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

package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/goactivate/activate/db"
	"github.com/goactivate/activate/services/kms"
	"github.com/goactivate/activate/services/productdb"
)

func TestDialableAddr(t *testing.T) {
	for in, want := range map[string]string{
		"0.0.0.0:8080":   "127.0.0.1:8080",
		":9000":          "127.0.0.1:9000",
		"[::]:9000":      "127.0.0.1:9000",
		"10.0.0.5:8080":  "10.0.0.5:8080",
		"not-an-address": "not-an-address",
	} {
		if got := dialableAddr(in); got != want {
			t.Errorf("dialableAddr(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestHandleArgs(t *testing.T) {
	if _, handled := handleArgs(nil); handled {
		t.Fatal("no arguments must run the server")
	}
	if code, handled := handleArgs([]string{"--version"}); !handled || code != 0 {
		t.Fatalf("--version = %d, %v", code, handled)
	}
}

// TestRunContextServesAndStops starts the whole server — config, database,
// migrations, router, listener — and stops it by cancelling the context.
func TestRunContextServesAndStops(t *testing.T) {
	addr := freeAddr(t)
	t.Setenv("ADDR", addr)
	t.Setenv("KMS_ADDR", "127.0.0.1:0")
	t.Setenv("DB_NAME", filepath.Join(t.TempDir(), "run.db"))
	t.Chdir(t.TempDir()) // so a developer's .env is not loaded

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- runContext(ctx) }()

	deadline := time.Now().Add(10 * time.Second)
	for {
		req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "http://"+addr+"/health", nil)
		resp, err := http.DefaultClient.Do(req)
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("/health = %d", resp.StatusCode)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("server did not come up: %v", err)
		}
		time.Sleep(50 * time.Millisecond)
	}

	cancel()
	if err := <-done; err != nil {
		t.Fatalf("runContext returned %v after cancel", err)
	}
}

func freeAddr(t *testing.T) string {
	t.Helper()
	l, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = l.Close() }()
	return l.Addr().String()
}

// TestMachinesAreAnsweredAndKept asks the running server for activation in
// each version of the protocol, as Windows and Office do, and finds each
// machine written down once the server has stopped: shutting down closes the
// KMS port and then writes down whatever was still waiting.
func TestMachinesAreAnsweredAndKept(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "run.db")
	kmsAddr := freeAddr(t)
	t.Setenv("ADDR", "127.0.0.1:0")
	t.Setenv("KMS_ADDR", kmsAddr)
	t.Setenv("DB_NAME", dbPath)
	t.Chdir(t.TempDir())

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- runContext(ctx) }()

	products := productdb.MustLoad()
	for _, version := range []uint16{4, 5, 6} {
		name := fmt.Sprintf("SMOKE-V%d", version)
		var err error
		for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
			askCtx, stop := context.WithTimeout(context.Background(), 5*time.Second)
			_, err = kms.Activate(askCtx, kmsAddr, products, kms.RequestOptions{Version: version, MachineName: name})
			stop()
			if err == nil {
				break
			}
		}
		if err != nil {
			t.Fatalf("v%d: %v", version, err)
		}
	}

	cancel()
	if err := <-done; err != nil {
		t.Fatalf("runContext returned %v after cancel", err)
	}

	gdb, err := gorm.Open(db.Dialector(db.DSN(dbPath)), db.Config(gormlogger.Discard))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if pool, err := gdb.DB(); err == nil {
			_ = pool.Close()
		}
	})
	var names []string
	if err := gdb.Raw("SELECT name FROM machines ORDER BY name").Scan(&names).Error; err != nil {
		t.Fatal(err)
	}
	if strings.Join(names, ",") != "SMOKE-V4,SMOKE-V5,SMOKE-V6" {
		t.Errorf("machines kept = %v", names)
	}
}
