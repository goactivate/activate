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
	"log/slog"
	"os"

	"github.com/goactivate/activate/config"
)

// BootstrapLogging builds the application logger and installs it as slog's
// default.
//
// It is returned *and* set as the default deliberately. Code that has a logger
// passed to it uses the returned one; code that cannot be reached by dependency
// injection — a library logging on its own, a goroutine recovering from a panic
// — falls back to slog.Default, and if that were left as the standard-library
// default it would write in a different format to a different stream. One
// configuration, wherever the line comes from.
func BootstrapLogging(cfg config.Config) *slog.Logger {
	opts := &slog.HandlerOptions{
		Level: cfg.App.LogLevel,
		// Source positions are worth their size in development and not in
		// production, where the message and its attributes are what get
		// searched and the file name is noise in every line.
		AddSource: !cfg.App.IsProduction(),
	}

	var handler slog.Handler
	if cfg.App.LogFormat == "json" {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		handler = slog.NewTextHandler(os.Stdout, opts)
	}

	// Logs go to stdout, not stderr. Everything this process writes is a record
	// of what it did rather than a diagnostic about its own execution, and
	// every collector that will read it — journald, Docker, a sidecar — treats
	// stderr as the error stream. Warnings and errors are marked by their level.
	logger := slog.New(handler).With(
		"service", "activate",
		"version", cfg.App.Version,
	)
	slog.SetDefault(logger)
	return logger
}
