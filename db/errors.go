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
	"errors"

	"gorm.io/gorm"
)

// The handle is opened with gorm.Config{TranslateError: true} and this
// package's dialect, whose Translate turns SQLite's constraint failures into
// GORM's shared sentinels. Without them, a duplicate key is the driver's own
// error type carrying an extended result code — 2067 for a unique index, 1555
// for a primary key — and every caller wanting to answer "was that a
// conflict?" has to import the driver and know both numbers.

// IsNotFound reports whether err is GORM's record-not-found error.
func IsNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}

// IsDuplicateKey reports whether err is a unique-constraint violation.
//
// This is what separates a 409 from a 500 on every create and rename in the
// API, so it is worth being exact about: it means the row conflicts with one
// that already exists, not that the request was malformed.
func IsDuplicateKey(err error) bool {
	return errors.Is(err, gorm.ErrDuplicatedKey)
}

// IsForeignKeyViolation reports whether err is a foreign-key violation.
//
// In practice this is almost always a delete that would orphan something — a
// row still referenced by another — and it deserves a message naming what is
// still pointing at it rather than a generic conflict.
func IsForeignKeyViolation(err error) bool {
	return errors.Is(err, gorm.ErrForeignKeyViolated)
}
