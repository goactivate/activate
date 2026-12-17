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
	"path/filepath"
	"strings"
	"testing"
)

// An empty variable reads as unset, so the empty-name case is checked on the
// struct rather than through the environment.
func TestDatabaseValidate(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		wantErr bool
	}{
		{"bare filename", "activate.db", false},
		{"absolute path", filepath.Join(t.TempDir(), "activate.db"), false},
		{"empty", "", true},
		// Resolved against the working directory, which for a systemd unit or a
		// container is rarely where anyone expects.
		{"relative path with directories", filepath.Join("data", "activate.db"), true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := DatabaseConfig{Name: tc.path}.validate()
			if !tc.wantErr {
				if err != nil {
					t.Fatalf("validate() = %v, want nil", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), "DB_NAME") {
				t.Fatalf("validate() = %v, want an error naming DB_NAME", err)
			}
		})
	}
}
