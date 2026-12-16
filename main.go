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

// Command activate is a KMS activation server for Windows and Office volume licences, with its web interface built in.
//
// This file is the composition root. Every dependency the server has is
// constructed here, in order, and passed explicitly to whatever needs it —
// there are no package-level service globals anywhere in this codebase. The
// cost is a long main; the benefit is that the answer to "what does this server
// consist of, and in what order does it come up?" is one file, and every piece
// of it can be built differently in a test.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/goactivate/activate/api"
	"github.com/goactivate/activate/api/metrics"
	"github.com/goactivate/activate/api/ui"
	v1 "github.com/goactivate/activate/api/v1"
	"github.com/goactivate/activate/config"
	"github.com/goactivate/activate/initializers"
	"github.com/goactivate/activate/middlewares"
	"github.com/goactivate/activate/migrations"
	"github.com/goactivate/activate/services/connect"
	"github.com/goactivate/activate/services/events"
	"github.com/goactivate/activate/services/kms"
	"github.com/goactivate/activate/services/machines"
	"github.com/goactivate/activate/services/productdb"
	"github.com/goactivate/activate/services/products"
	"github.com/goactivate/activate/services/selftest"
	"github.com/goactivate/activate/services/settings"

	// The container image has no time zone database, and TZ names the zone
	// the server's times are given in.
	_ "time/tzdata"
)

// Version is stamped in at build time with -ldflags "-X main.Version=...".
// The Makefile and the release workflow both set it; a plain `go build` leaves
// it as "dev", which is the honest answer for a binary built from a working
// tree.
var Version = "dev"

func main() {
	if code, handled := handleArgs(os.Args[1:]); handled {
		os.Exit(code)
	}
	if err := run(); err != nil {
		// Nothing here can assume the logger exists: run() fails before it in
		// two cases — an unparseable .env and an invalid config — and those are
		// exactly the ones a user most needs to see.
		fmt.Fprintf(os.Stderr, "activate: %v\n", err)
		os.Exit(1)
	}
}

// handleArgs deals with the arguments that must work without configuration.
//
// Settings come from the environment, not from flags, so this is deliberately
// not a flag package: --version has to answer on a machine with no database,
// and `healthcheck` has to run inside a scratch container that has no shell
// and no curl.
func handleArgs(args []string) (code int, handled bool) {
	if len(args) == 0 {
		return 0, false
	}
	switch args[0] {
	case "--version", "-v", "version":
		fmt.Printf("activate, version %s (%s, %s/%s)\n",
			Version, runtime.Version(), runtime.GOOS, runtime.GOARCH)
		return 0, true

	case "--help", "-h", "help":
		printUsage()
		return 0, true

	case "healthcheck":
		return healthcheck(), true

	case "ask":
		return ask(args[1:], os.Stdout, os.Stderr), true
	}
	return 0, false
}

func printUsage() {
	fmt.Print(`activate — a KMS activation server for Windows and Office volume licences, with its web interface built in

Usage:
  activate                 run the server
  activate healthcheck     probe /health on ADDR; exit 0 if healthy
  activate ask [HOST:PORT] ask a KMS server for activation as a machine does, and
                           say what it answered; activate ask -h for its flags
  activate --version       print the version
  activate --help          print this message

Configuration is read from the environment, or from a .env file in the working
directory. See .env.example for every variable and its default.
`)
}

// healthcheck probes the server's own /health endpoint.
//
// This exists so the container image can have a HEALTHCHECK. The image is built
// on scratch and contains nothing but the binary, so there is no curl to call —
// the binary has to be able to check itself. Kubernetes should use an httpGet
// probe instead, which is made by the kubelet and never enters the container.
func healthcheck() int {
	cfg := config.Load()
	addr := dialableAddr(cfg.Server.Addr)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+addr+"/health", nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "healthcheck: %v\n", err)
		return 1
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "healthcheck: %v\n", err)
		return 1
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		fmt.Fprintf(os.Stderr, "healthcheck: %s\n", resp.Status)
		return 1
	}
	return 0
}

// dialableAddr turns a listen address into one the healthcheck can connect to.
//
// The server listens on every interface so that it is reachable from other
// machines, but the probe runs on the same host and has to dial something
// local. A wildcard host is a bind address, not a destination, so it is
// replaced rather than relied upon. Only the host is rewritten, so any port
// works.
func dialableAddr(listen string) string {
	host, port, err := net.SplitHostPort(listen)
	if err != nil {
		return listen
	}
	switch host {
	case "", "0.0.0.0", "::", "[::]":
		return net.JoinHostPort("127.0.0.1", port)
	default:
		return listen
	}
}

func run() error {
	// NotifyContext, not a signal channel: a signal becomes a cancelled
	// context, which is the one way runContext is ever told to stop. A test
	// stops the whole server by calling cancel, and goes down exactly the path
	// a Ctrl-C does.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	return runContext(ctx)
}

// runContext is run with the shutdown signal supplied by the caller.
//
// Split out so a test can start the whole server — config, database, router,
// listener — and stop it by cancelling a context, rather than by sending itself
// a signal.
func runContext(ctx context.Context) error {
	started := time.Now()
	if err := initializers.LoadEnv(""); err != nil {
		return err
	}

	cfg := config.Load()
	cfg.App.Version = Version

	warnings, err := cfg.Validate()
	if err != nil {
		return err
	}

	log := initializers.BootstrapLogging(cfg)

	// Replayed here rather than logged inside Validate, which runs before the
	// logger it is validating the configuration of exists.
	for _, w := range warnings {
		log.Warn(w)
	}

	log.Info("starting activate",
		"env", cfg.App.Env,
		"addr", cfg.Server.Addr,
		"go", runtime.Version(),
	)

	gdb, err := initializers.InitDatabase(ctx, cfg, log)
	if err != nil {
		return err
	}
	defer func() {
		if sqlDB, err := gdb.DB(); err == nil {
			_ = sqlDB.Close()
		}
	}()

	// Migrations run at every startup, and there is deliberately no command to
	// run them separately: a second step is a step that gets skipped, and a
	// server running against a schema older than its code fails in ways much
	// harder to diagnose than a slow first boot.
	pending, err := migrations.Pending(gdb)
	if err != nil {
		return err
	}
	if len(pending) > 0 {
		log.Info("applying migrations", "count", len(pending), "pending", pending)
	}
	if err := migrations.Run(gdb); err != nil {
		return err
	}

	// Applied is not the same as correct. Checked here rather than trusted,
	// because the alternative failure is a server that starts, reports itself
	// healthy, and 500s on every query against a table that was never created.
	if err := migrations.Verify(gdb); err != nil {
		return err
	}

	// The product database is built into the binary. It is parsed once, here,
	// and shared by everything that names a product.
	productDB, err := productdb.Load()
	if err != nil {
		return fmt.Errorf("read the product database: %w", err)
	}
	broker := events.New()

	// The settings hold the host's identity, so they are read, or made on a
	// first start, before anything can answer a machine.
	settingsService := settings.New(gdb, productDB, broker, log)
	if err := settingsService.Load(ctx); err != nil {
		return err
	}

	catalog := products.New(productDB)
	machinesService := machines.New(gdb, catalog, broker, log)
	machinesService.Start()

	// Start does not fail: a port that is taken is retried until it is free,
	// and the web interface stays up to say so in the meantime.
	kmsServer := kms.NewServer(cfg.Server.KMSAddr, kms.NewHandler(productDB, settingsService.KMS, machinesService, log), log)
	kmsServer.Start(ctx)

	pruneCtx, stopPruning := context.WithCancel(ctx)
	pruned := make(chan struct{})
	go func() {
		defer close(pruned)
		machinesService.RunPruner(pruneCtx, settingsService.Rules)
	}()

	reg := metrics.NewRegistry(Version)

	deps := api.Deps{
		Config:  cfg,
		Log:     log,
		Metrics: reg,
		DB:      gdb,
		V1: v1.Deps{
			Config:   cfg,
			Log:      log,
			Started:  started,
			Location: time.Local,
			// The pages' event streams end when the server begins to stop,
			// rather than holding it until its shutdown timeout runs out.
			Stopping: ctx.Done(),
			KMS:      kmsServer,
			Settings: settingsService,
			Machines: machinesService,
			Catalog:  catalog,
			SelfTest: selftest.New(productDB, kmsServer.Status),
			Connect:  connect.New(nil),
			Events:   broker,
		},
	}

	r := newEngine(cfg, log, reg)
	api.RegisterAPI(r, deps)
	api.RegisterFallback(r, deps) // last: claims NoRoute

	err = serve(ctx, newServer(cfg, r), cfg, log)

	// The KMS port closes first, so that nothing new reaches the recorder; the
	// recorder then writes down what is still waiting, and only after that
	// does the database close, in the defer above.
	stopPruning()
	<-pruned
	stopCtx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()
	if kerr := kmsServer.Shutdown(stopCtx); kerr != nil {
		log.Warn("the KMS port did not close cleanly", "error", kerr)
	}
	if rerr := machinesService.Stop(stopCtx); rerr != nil {
		log.Warn("requests were still waiting to be written down at shutdown", "error", rerr)
	}
	return err
}

// newEngine builds the Gin engine.
//
// gin.New, never gin.Default: Default installs Gin's own logger and recovery,
// which write their own format to stderr and would sit alongside — not instead
// of — the ones below.
//
// The order of these is load-bearing:
//
//	RequestID   first, because everything after it logs through the logger it installs
//	Metrics     outside Recovery, so a panicking request is still counted, with its real status
//	Recovery    turns a panic into a logged 500 rather than a dropped connection
//	Security    headers set before any handler can write a body
//	Logger      last, so the line it writes reports the status the others produced
func newEngine(cfg config.Config, log *slog.Logger, reg *metrics.Registry) *gin.Engine {
	if cfg.App.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(
		middlewares.RequestID(log),
		reg.Middleware(),
		middlewares.Recovery(),
		middlewares.SecurityHeaders(cfg.Server.HSTSEnabled, ui.ScriptHashes()...),
		middlewares.SkipPaths(middlewares.RequestLogger(), "/health", "/metrics"),
	)

	// Off by default, Gin answers a wrong method with the 404 the NoRoute
	// handler produces — which for this server means the HTML shell, for an API
	// path that exists. Answering 405 tells the client what actually happened.
	r.HandleMethodNotAllowed = true
	r.NoMethod(func(c *gin.Context) {
		c.AbortWithStatusJSON(http.StatusMethodNotAllowed, gin.H{
			"error": "method not allowed",
			"code":  "method_not_allowed",
		})
	})

	// Empty means trust nobody, so ClientIP is the peer address and a client
	// cannot forge its own IP with an X-Forwarded-For header.
	if err := r.SetTrustedProxies(cfg.Server.TrustedProxies); err != nil {
		log.Warn("could not set trusted proxies; falling back to trusting none", "error", err)
		_ = r.SetTrustedProxies(nil)
	}

	return r
}

func newServer(cfg config.Config, h http.Handler) *http.Server {
	return &http.Server{
		Addr:              cfg.Server.Addr,
		Handler:           h,
		ReadHeaderTimeout: cfg.Server.ReadHeaderTimeout,
		ReadTimeout:       cfg.Server.ReadTimeout,
		WriteTimeout:      cfg.Server.WriteTimeout,
		IdleTimeout:       cfg.Server.IdleTimeout,
	}
}

// serve runs the listener until the context is cancelled, then drains it.
func serve(ctx context.Context, srv *http.Server, cfg config.Config, log *slog.Logger) error {
	errCh := make(chan error, 1)
	go func() {
		log.Info("listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("listen on %s: %w", srv.Addr, err)
			return
		}
		errCh <- nil
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	log.Info("shutting down", "timeout", cfg.Server.ShutdownTimeout.String())

	// context.WithoutCancel: ctx is already done, and passing it to Shutdown
	// would abort the drain immediately — which is the opposite of what a
	// graceful shutdown is for.
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cfg.Server.ShutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		// Deadline exceeded here means requests were still in flight when the
		// timeout ran out: the difference between a clean restart and one that
		// cut somebody off.
		return fmt.Errorf("shutdown: %w", err)
	}
	if err := <-errCh; err != nil {
		return err
	}
	log.Info("stopped")
	return nil
}
