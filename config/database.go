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

package config

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/goactivate/activate/utils"
)

// DatabaseConfig covers the SQLite database.
//
// SQLite is the only engine. Activate is one server on an internal network
// keeping a modest amount of state, and a database that is a single file —
// nothing to install, nothing else to keep running — is worth more here than
// anything a database server would add. That is also why there is so little to
// configure: there is no host, no credential and no pool to tune.
type DatabaseConfig struct {
	// Name is the path to the database file, from DB_NAME.
	Name string

	// SlowQueryThreshold is the duration above which a query is logged at warn.
	SlowQueryThreshold time.Duration
}

// loadDatabase reads the database settings.
func loadDatabase() DatabaseConfig {
	return DatabaseConfig{
		Name:               utils.GetEnv("DB_NAME", "activate.db"),
		SlowQueryThreshold: utils.GetEnvAsDuration("DB_SLOW_QUERY_THRESHOLD", 200*time.Millisecond),
	}
}

func (d DatabaseConfig) validate() error {
	if d.Name == "" {
		return errors.New("DB_NAME must be set: it is the path to the SQLite database file")
	}
	// A relative path is resolved against the working directory, which for
	// a systemd unit or a container is rarely where anyone expects.
	if !filepath.IsAbs(d.Name) && strings.Contains(d.Name, string(filepath.Separator)) {
		return fmt.Errorf("DB_NAME %q is a relative path with directories in it; use an absolute path or a bare filename", d.Name)
	}
	return nil
}
