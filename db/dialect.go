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

// Package db is where this codebase keeps what it knows about SQLite.
//
// Callers ask this package for what they want — a row lock, a case-insensitive
// match, NULLs ordered last, a write that survives contention — and it decides
// how to say that to SQLite, including deciding that the answer is "do
// nothing". Each of those has a quirk that is easy to get subtly wrong at a
// call site: there are no row locks, LIKE ignores case only for ASCII, NULLs
// sort first, and with one writer at a time, contention arrives as "database
// is locked". Kept here, each is decided once, tested once and explained once,
// rather than rediscovered by whoever writes the next query.
package db

import (
	"gorm.io/gorm"
)

// LockForUpdate marks a read that a later write in the same transaction
// depends on, and adds nothing to the query.
//
// SQLite has no row locks, and rejects FOR UPDATE as a syntax error. The
// exclusion the caller is asking for comes from WithTx instead: it runs one
// write transaction at a time in this process, and a write that would act on a
// read another process has since changed fails as "database is locked", which
// WithTx retries. Calling this still says at the call site that the read is
// one the write relies on.
func LockForUpdate(gdb *gorm.DB) *gorm.DB { return gdb }

// LockForShare marks a read that must not change before the transaction ends,
// and adds nothing to the query, for the same reasons as LockForUpdate.
func LockForShare(gdb *gorm.DB) *gorm.DB { return gdb }

// ILike adds a case-insensitive LIKE condition on one column.
//
// SQLite's LIKE already ignores case, for ASCII letters only: "debian" finds
// "Debian", but "é" does not find "É". That covers the identifiers this
// service searches on — names, hostnames, keys — and LOWER() would not widen
// it, because SQLite's lower() is ASCII-only too, and wrapping the column in it
// would only defeat any index. Callers use this rather than writing LIKE
// themselves so that a search meant to ignore case says so.
func ILike(gdb *gorm.DB, column, pattern string) *gorm.DB {
	return gdb.Where(column+" LIKE ?", pattern)
}

// OrILike is ILike as an OR condition, for building a search across columns.
func OrILike(gdb *gorm.DB, column, pattern string) *gorm.DB {
	return gdb.Or(column+" LIKE ?", pattern)
}

// NullsLast orders by a column with NULLs sorted last, in either direction.
//
// SQLite treats NULL as smaller than any value, so by default it sorts first
// ascending and last descending. A list ordered by an optional column — a
// last-seen time, an expiry — would lead with every row that has no value,
// which is rarely what anyone is looking for, and reversing the order would
// move them all to the other end.
func NullsLast(gdb *gorm.DB, column string, desc bool) *gorm.DB {
	return gdb.Order(orderDirection(column, desc) + " NULLS LAST")
}

func orderDirection(column string, desc bool) string {
	if desc {
		return column + " DESC"
	}
	return column + " ASC"
}
