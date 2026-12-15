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

func TestLoadDefaultsValidate(t *testing.T) {
	t.Setenv("DB_NAME", "")
	cfg := Load()
	if _, err := cfg.Validate(); err != nil {
		t.Fatalf("defaults must validate: %v", err)
	}
	if cfg.Database.Name != "activate.db" {
		t.Fatalf("default DB_NAME = %q, want activate.db", cfg.Database.Name)
	}
	// Windows and Office look for port 1688; people use the web interface on
	// 8080. Both on every interface, since both are used from other machines.
	if cfg.Server.KMSAddr != ":1688" || cfg.Server.Addr != ":8080" {
		t.Fatalf("default KMS_ADDR, ADDR = %q, %q; want :1688, :8080", cfg.Server.KMSAddr, cfg.Server.Addr)
	}
}

func TestValidateRejects(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		want string
	}{
		{"bad env", map[string]string{"APP_ENV": "staging"}, "APP_ENV"},
		{"bad log format", map[string]string{"LOG_FORMAT": "xml"}, "LOG_FORMAT"},
		{"bad addr", map[string]string{"ADDR": "nope"}, "ADDR"},
		{"bad kms addr", map[string]string{"KMS_ADDR": "nope"}, "KMS_ADDR"},
		{"one port for both", map[string]string{"ADDR": ":9000", "KMS_ADDR": "127.0.0.1:9000"}, "KMS_ADDR"},
		{"relative database path", map[string]string{"DB_NAME": filepath.Join("data", "activate.db")}, "DB_NAME"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for k, v := range tt.env {
				t.Setenv(k, v)
			}
			_, err := Load().Validate()
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Validate() = %v, want an error naming %s", err, tt.want)
			}
		})
	}
}
