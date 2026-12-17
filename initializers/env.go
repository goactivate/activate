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

// Package initializers builds the process's external dependencies — the logger
// and the database handle — from a validated config.
//
// Each function here takes what it needs as arguments and returns what it made.
// Nothing is stored in a package-level variable, so main decides the order
// things are constructed in and every one of them can be built differently in a
// test.
package initializers

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/goactivate/activate/utils"
)

// LoadEnv loads a .env file into the environment if one is present.
//
// A missing file is not an error: .env is a convenience for running from a
// checkout, and every deployed form of this server — container, systemd unit,
// Kubernetes — sets real environment variables instead. An unparseable file is
// an error, because it means someone intended settings that are not being
// applied, and starting with silently-default configuration is worse than not
// starting.
//
// Values already set in the environment win, which is what makes
// `DB_NAME=/tmp/scratch.db ./activate` work in a directory whose .env names the
// real database. A variable set to the empty string counts as unset here, as it
// does in config, so a blank left in a compose file does not hide the value the
// file gives it.
func LoadEnv(path string) error {
	if path == "" {
		path = ".env"
	}
	f, err := os.Open(filepath.Clean(path))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("open %s: %w", path, err)
	}
	defer func() { _ = f.Close() }()

	vars, err := utils.ParseDotEnv(f)
	if err != nil {
		return fmt.Errorf("load %s: %w", path, err)
	}
	for key, value := range vars {
		if current, set := os.LookupEnv(key); set && current != "" {
			continue
		}
		if err := os.Setenv(key, value); err != nil {
			return fmt.Errorf("load %s: set %s: %w", path, key, err)
		}
	}
	return nil
}
