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
	"context"
	"fmt"

	"gorm.io/gorm"
)

// Backup writes a copy of the whole database to path, as it stands at one
// moment, while the server goes on using it.
//
// VACUUM INTO is SQLite's way to do that. It reads the database inside one
// read transaction, so the copy is consistent however busy the server is, and
// writes a fresh, compacted file that SQLite opens as it is: no WAL file goes
// with it, and nothing needs replaying. Copying the file instead would copy it
// half-written whenever a write was in flight, and leave out whatever the WAL
// still held.
//
// path must not exist, or must be an empty file; SQLite refuses to write over
// anything else.
func Backup(ctx context.Context, gdb *gorm.DB, path string) error {
	if err := gdb.WithContext(ctx).Exec("VACUUM INTO ?", path).Error; err != nil {
		return fmt.Errorf("back up the database to %s: %w", path, err)
	}
	return nil
}
