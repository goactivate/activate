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
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/goactivate/activate/config"
	"github.com/goactivate/activate/initializers"
)

func TestLoadEnv(t *testing.T) {
	t.Run("missing file is not an error", func(t *testing.T) {
		// .env is a convenience for running from a checkout; every deployed
		// form of this server sets real environment variables instead.
		if err := initializers.LoadEnv(filepath.Join(t.TempDir(), "absent.env")); err != nil {
			t.Fatalf("LoadEnv on a missing file = %v, want nil", err)
		}
	})

	t.Run("loads values", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), ".env")
		if err := os.WriteFile(path, []byte("ACTIVATE_TEST_FROM_DOTENV=yes\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		t.Setenv("ACTIVATE_TEST_FROM_DOTENV", "")
		_ = os.Unsetenv("ACTIVATE_TEST_FROM_DOTENV")

		if err := initializers.LoadEnv(path); err != nil {
			t.Fatalf("LoadEnv = %v", err)
		}
		if got := os.Getenv("ACTIVATE_TEST_FROM_DOTENV"); got != "yes" {
			t.Fatalf("value = %q, want yes", got)
		}
		t.Cleanup(func() { _ = os.Unsetenv("ACTIVATE_TEST_FROM_DOTENV") })
	})

	t.Run("the environment wins over the file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), ".env")
		if err := os.WriteFile(path, []byte("ACTIVATE_TEST_PRECEDENCE=from-file\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		t.Setenv("ACTIVATE_TEST_PRECEDENCE", "from-env")

		if err := initializers.LoadEnv(path); err != nil {
			t.Fatalf("LoadEnv = %v", err)
		}
		// This is what makes `DB_NAME=/tmp/scratch.db ./activate` work in a
		// directory whose .env names the real database.
		if got := os.Getenv("ACTIVATE_TEST_PRECEDENCE"); got != "from-env" {
			t.Fatalf("value = %q, want the environment to win", got)
		}
	})

	t.Run("an unparseable file is an error", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), ".env")
		if err := os.WriteFile(path, []byte("this is not = a valid \x00 line\n\x00\x00"), 0o600); err != nil {
			t.Fatal(err)
		}
		// Starting with silently-default configuration is worse than not
		// starting: the operator intended settings that are not being applied.
		err := initializers.LoadEnv(path)
		if err == nil {
			t.Fatal("LoadEnv accepted a file it cannot read")
		}
		if !strings.Contains(err.Error(), "line 1") {
			t.Errorf("error %q does not say which line", err)
		}
	})

	t.Run("an empty variable counts as unset", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), ".env")
		if err := os.WriteFile(path, []byte("ACTIVATE_TEST_BLANK=from-file\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		// A compose file with the variable left blank, as config treats it.
		t.Setenv("ACTIVATE_TEST_BLANK", "")

		if err := initializers.LoadEnv(path); err != nil {
			t.Fatalf("LoadEnv = %v", err)
		}
		if got := os.Getenv("ACTIVATE_TEST_BLANK"); got != "from-file" {
			t.Fatalf("value = %q, want the file's value", got)
		}
	})
}

func TestBootstrapLogging(t *testing.T) {
	tests := []struct {
		format string
		env    string
	}{
		{format: "text", env: config.EnvDevelopment},
		{format: "json", env: config.EnvProduction},
	}

	for _, tc := range tests {
		t.Run(tc.format, func(t *testing.T) {
			cfg := config.Config{App: config.AppConfig{
				Env: tc.env, Version: "test", LogFormat: tc.format,
			}}
			if log := initializers.BootstrapLogging(cfg); log == nil {
				t.Fatal("BootstrapLogging returned nil")
			}
		})
	}
}
