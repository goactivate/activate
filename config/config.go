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

// Package config turns the process environment into one validated Config value.
//
// The rule this package exists to enforce: configuration is read exactly once,
// in main, and passed down explicitly. Nothing else in this codebase calls
// os.Getenv at the point of use. That is what makes the settings a server is
// running under knowable from one place, testable without touching the
// environment, and impossible to change halfway through a request.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"strings"
	"time"

	"github.com/goactivate/activate/utils"
)

// Application environments.
const (
	EnvDevelopment = "development"
	EnvProduction  = "production"
)

// Config is the whole of the server's configuration.
//
// Add a sub-struct per subsystem (SSO, a worker, an outbound integration)
// rather than growing the existing ones, and give each its own validate method
// that Validate calls.
type Config struct {
	App      AppConfig
	Server   ServerConfig
	Database DatabaseConfig
}

// AppConfig covers process-wide behaviour that is not specific to one subsystem.
type AppConfig struct {
	// Env is "development" or "production". It decides Gin's mode and whether
	// slog records source positions.
	Env string

	// Version is stamped in at build time and reported by --version, /health
	// and the startup log line.
	Version string

	LogLevel  slog.Level
	LogFormat string // "text" or "json"
}

// IsProduction reports whether the server is running in its hardened mode.
func (a AppConfig) IsProduction() bool { return a.Env == EnvProduction }

// ServerConfig covers the two listeners: the web interface's, and the KMS port
// machines ask on.
type ServerConfig struct {
	Addr string

	// KMSAddr is where machines ask for activation, from KMS_ADDR. Windows and
	// Office look for a KMS host on port 1688 unless they are told otherwise.
	KMSAddr string

	ReadHeaderTimeout time.Duration
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
	ShutdownTimeout   time.Duration

	// TrustedProxies is passed to Gin. Empty means trust nobody, which is the
	// safe default: with no trusted proxies Gin reports the peer address, and a
	// client cannot forge its own IP by sending X-Forwarded-For.
	TrustedProxies []string

	// HSTSEnabled is opt-in because the header is sticky. A browser that has
	// seen it will refuse plain HTTP to this host for max-age seconds, which
	// is unrecoverable from the server side if it was sent by mistake.
	HSTSEnabled bool

	// MetricsToken, when set, is required as a bearer token on /metrics.
	MetricsToken string
}

// Load reads the environment into a Config. It does not validate; call Validate
// on the result.
func Load() Config {
	return Config{
		App: AppConfig{
			Env:       strings.ToLower(utils.GetEnv("APP_ENV", EnvDevelopment)),
			Version:   utils.GetEnv("APP_VERSION", "dev"),
			LogLevel:  parseLogLevel(utils.GetEnv("LOG_LEVEL", "info")),
			LogFormat: strings.ToLower(utils.GetEnv("LOG_FORMAT", "text")),
		},
		Server: ServerConfig{
			// Every interface by default. Activate is used from the other
			// machines on the network it serves, and on loopback it would
			// answer none of them.
			Addr:    utils.GetEnv("ADDR", ":8080"),
			KMSAddr: utils.GetEnv("KMS_ADDR", ":1688"),

			// ReadHeaderTimeout bounds a connection that has opened and sent
			// nothing, which is what a slowloris is, and it is cheap to hold
			// thousands of them.
			ReadHeaderTimeout: utils.GetEnvAsDuration("SERVER_READ_HEADER_TIMEOUT", 10*time.Second),
			ReadTimeout:       utils.GetEnvAsDuration("SERVER_READ_TIMEOUT", 30*time.Second),
			WriteTimeout:      utils.GetEnvAsDuration("SERVER_WRITE_TIMEOUT", 60*time.Second),
			IdleTimeout:       utils.GetEnvAsDuration("SERVER_IDLE_TIMEOUT", 120*time.Second),
			ShutdownTimeout:   utils.GetEnvAsDuration("SERVER_SHUTDOWN_TIMEOUT", 20*time.Second),

			TrustedProxies: utils.GetEnvAsSlice("TRUSTED_PROXIES", nil),
			HSTSEnabled:    utils.GetEnvAsBool("HSTS_ENABLED", false),
			MetricsToken:   utils.GetEnv("METRICS_TOKEN", ""),
		},
		Database: loadDatabase(),
	}
}

// Validate reports the first fatal problem with the configuration, and returns
// any non-fatal concerns as warnings for the caller to log.
//
// Warnings are returned rather than logged because Validate runs before the
// logger exists — the log level and format it configures are themselves part of
// what is being validated. main replays them once there is somewhere to write.
func (c Config) Validate() (warnings []string, err error) {
	switch c.App.Env {
	case EnvDevelopment, EnvProduction:
	default:
		return nil, fmt.Errorf("APP_ENV must be %q or %q, got %q", EnvDevelopment, EnvProduction, c.App.Env)
	}

	switch c.App.LogFormat {
	case "text", "json":
	default:
		return nil, fmt.Errorf("LOG_FORMAT must be \"text\" or \"json\", got %q", c.App.LogFormat)
	}

	webHost, webPort, err := net.SplitHostPort(c.Server.Addr)
	if err != nil {
		return nil, fmt.Errorf("ADDR %q is not host:port: %w", c.Server.Addr, err)
	}
	kmsHost, kmsPort, err := net.SplitHostPort(c.Server.KMSAddr)
	if err != nil {
		return nil, fmt.Errorf("KMS_ADDR %q is not host:port: %w", c.Server.KMSAddr, err)
	}
	// Both on one port, the second listener could never start. Port 0, a free
	// port of the system's choosing, is the exception.
	if kmsPort == webPort && kmsPort != "0" && sameHost(kmsHost, webHost) {
		return nil, fmt.Errorf("KMS_ADDR and ADDR both use port %s: machines and the web interface need a port each", kmsPort)
	}

	if c.Server.ShutdownTimeout <= 0 {
		return nil, errors.New("SERVER_SHUTDOWN_TIMEOUT must be greater than zero")
	}

	if err := c.Database.validate(); err != nil {
		return nil, err
	}

	// A metrics endpoint reachable without a token exposes the shape of the
	// installation to anyone who can reach the port. That is a reasonable
	// trade on a private interface and a poor one in production, so it warns
	// rather than fails.
	if c.App.IsProduction() && c.Server.MetricsToken == "" {
		warnings = append(warnings, "METRICS_TOKEN is unset: /metrics is readable by anyone who can reach the server")
	}

	return warnings, nil
}

// sameHost reports whether two listen hosts could be the same address: equal,
// or either of them every address.
func sameHost(a, b string) bool {
	every := func(h string) bool { return h == "" || h == "0.0.0.0" || h == "::" }
	return a == b || every(a) || every(b)
}

func parseLogLevel(v string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
