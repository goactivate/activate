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

package initializers

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// gormSlog adapts GORM's logger interface onto slog, so database output is the
// same shape as everything else this process writes.
//
// GORM's own logger writes preformatted lines to an io.Writer. Left alone it
// produces unstructured text in the middle of a JSON log stream, which is
// exactly the output nothing can parse and everyone has to read by eye.
type gormSlog struct {
	log      *slog.Logger
	level    gormlogger.LogLevel
	slowerFn time.Duration
}

// newGormLogger returns a GORM logger that writes through log.
func newGormLogger(log *slog.Logger, slowThreshold time.Duration, level gormlogger.LogLevel) gormlogger.Interface {
	return &gormSlog{
		log:      log.With("component", "gorm"),
		level:    level,
		slowerFn: slowThreshold,
	}
}

func (g *gormSlog) LogMode(level gormlogger.LogLevel) gormlogger.Interface {
	clone := *g
	clone.level = level
	return &clone
}

func (g *gormSlog) Info(ctx context.Context, msg string, args ...any) {
	if g.level >= gormlogger.Info {
		g.log.InfoContext(ctx, msg, "args", args)
	}
}

func (g *gormSlog) Warn(ctx context.Context, msg string, args ...any) {
	if g.level >= gormlogger.Warn {
		g.log.WarnContext(ctx, msg, "args", args)
	}
}

func (g *gormSlog) Error(ctx context.Context, msg string, args ...any) {
	if g.level >= gormlogger.Error {
		g.log.ErrorContext(ctx, msg, "args", args)
	}
}

// Trace is called once per statement with its timing and error.
func (g *gormSlog) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	if g.level <= gormlogger.Silent {
		return
	}

	elapsed := time.Since(begin)
	sql, rows := fc()

	switch {
	// ErrRecordNotFound is excluded because it is not an error condition here:
	// every "does this already exist?" check produces one, and logging them at
	// error level fills the log with the successful path of ordinary requests.
	case err != nil && !errors.Is(err, gorm.ErrRecordNotFound) && g.level >= gormlogger.Error:
		g.log.ErrorContext(ctx, "query failed",
			"error", err,
			"duration_ms", elapsed.Milliseconds(),
			"rows", rows,
			"sql", sql,
		)

	case g.slowerFn > 0 && elapsed > g.slowerFn && g.level >= gormlogger.Warn:
		g.log.WarnContext(ctx, "slow query",
			"duration_ms", elapsed.Milliseconds(),
			"threshold_ms", g.slowerFn.Milliseconds(),
			"rows", rows,
			"sql", sql,
		)

	case g.level >= gormlogger.Info:
		g.log.DebugContext(ctx, "query",
			"duration_ms", elapsed.Milliseconds(),
			"rows", rows,
			"sql", sql,
		)
	}
}
