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
	"errors"
	"fmt"
	"math/rand/v2"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"
)

// writeMu serialises the transactions WithTx runs.
//
// SQLite allows one writer at a time for the whole database. Two goroutines
// starting write transactions concurrently do not deadlock — the second gets
// SQLITE_BUSY — but with busy_timeout set they each sit for ten seconds first,
// which turns a fast conflict into a slow one and makes a burst of concurrent
// writes look like the server has hung. Taking the lock in-process means the
// second waits on a mutex instead, and the retry loop below only ever has to
// deal with genuine cross-process contention.
//
// It is process-wide rather than per-handle because it is standing in for a
// lock on a file, and two handles opened on the same file are the same
// database.
var writeMu sync.Mutex

// WithTx runs fn inside a transaction, retrying transient conflicts.
//
// retries is the number of attempts beyond the first. Zero means run once.
func WithTx(ctx context.Context, gdb *gorm.DB, retries int, fn func(tx *gorm.DB) error) error {
	writeMu.Lock()
	defer writeMu.Unlock()

	var err error
	for attempt := 0; attempt <= retries; attempt++ {
		if attempt > 0 {
			// Exponential backoff with jitter. The jitter is the part that
			// matters: without it, two writers that collided will back off for
			// exactly the same interval and collide again.
			base := time.Duration(1<<uint(attempt-1)) * 10 * time.Millisecond
			// math/rand rather than crypto/rand, deliberately. This decides how
			// long to wait before retrying a database conflict; it is not a
			// secret, is never exposed, and predicting it gains an attacker
			// nothing. crypto/rand would cost a syscall per retry to defend
			// against nobody.
			jitter := time.Duration(rand.Int64N(int64(base) + 1)) //nolint:gosec // backoff jitter, not a secret
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(base + jitter):
			}
		}

		err = gdb.WithContext(ctx).Transaction(fn)
		if err == nil {
			return nil
		}
		if !isRetryable(err) {
			return err
		}
		// A cancelled context will not become retryable by waiting.
		if ctx.Err() != nil {
			return errors.Join(err, ctx.Err())
		}
	}
	return fmt.Errorf("transaction failed after %d attempts: %w", retries+1, err)
}

// isRetryable reports whether an error is a transient conflict rather than a
// problem with the statement.
//
// This is string matching, which is unpleasant: GORM's TranslateError covers
// not-found, duplicate keys and foreign keys, but has no sentinel for
// contention, and the alternative is importing the driver to compare result
// codes. SQLite words contention two ways. "database is locked" is SQLITE_BUSY:
// another connection held the write lock past busy_timeout, or committed after
// this transaction read. "database table is locked" is SQLITE_LOCKED, a
// conflict within one connection. Matching is deliberately narrow — anything
// not recognised is treated as fatal, so a real bug surfaces immediately
// instead of being retried into a timeout.
func isRetryable(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "database is locked") ||
		strings.Contains(msg, "database table is locked")
}
