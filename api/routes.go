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

// Package api registers everything this server answers on over HTTP.
//
// RegisterAPI is the map of the server: what is mounted, and where. Each part it
// mounts registers its own paths, so this file tells you the shape of the
// server without holding every path in your head.
package api

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/goactivate/activate/api/metrics"
	"github.com/goactivate/activate/api/script"
	v1 "github.com/goactivate/activate/api/v1"
	"github.com/goactivate/activate/apierr"
	"github.com/goactivate/activate/config"
	"github.com/goactivate/activate/middlewares/response"
)

// Deps is everything the API needs, constructed in main and passed in.
type Deps struct {
	Config  config.Config
	Log     *slog.Logger
	Metrics *metrics.Registry
	DB      *gorm.DB
	// V1 is what version 1 of the API needs. The script at /activate.ps1
	// shares its settings and its catalog.
	V1 v1.Deps
}

// RegisterAPI mounts everything that is not the fallback: what exists outside
// a version, then the version.
func RegisterAPI(r *gin.Engine, d Deps) {
	r.GET("/health", healthHandler(d))

	if d.Metrics != nil {
		r.GET("/metrics", metrics.RequireToken(d.Config.Server.MetricsToken), d.Metrics.Handler())
	}

	// The one-command script is at the root, outside the version: its
	// address is typed by people, on the machine to activate.
	script.RegisterRoutes(r, script.NewHandler(d.V1.Settings, d.V1.Catalog))

	v1.RegisterRoutes(r.Group("/api/v1"), d.V1)
}

// RegisterFallback answers every path the router did not match with the
// standard JSON 404, rather than Gin's plain-text one, so a client never has to
// parse a second error shape.
func RegisterFallback(r *gin.Engine, _ Deps) {
	r.NoRoute(func(c *gin.Context) {
		response.Fail(c, apierr.NotFound("no such endpoint"))
	})
}

// healthResponse is what /health returns.
//
// It reports the pieces separately rather than a single boolean, because the
// failure modes need different responses from whoever is looking: a database
// that is unreachable is an outage, and an interface that was not compiled in
// is a build problem.
type healthResponse struct {
	Status   string `json:"status"`
	Version  string `json:"version"`
	Database string `json:"database"`
}

func healthHandler(d Deps) gin.HandlerFunc {
	return func(c *gin.Context) {
		resp := healthResponse{
			Status:   "ok",
			Version:  d.Config.App.Version,
			Database: "ok",
		}

		status := http.StatusOK
		if d.DB == nil {
			resp.Status, resp.Database, status = "degraded", "not configured", http.StatusServiceUnavailable
		} else if sqlDB, err := d.DB.DB(); err != nil {
			resp.Status, resp.Database, status = "degraded", "unavailable", http.StatusServiceUnavailable
		} else if err := sqlDB.PingContext(c.Request.Context()); err != nil {
			resp.Status, resp.Database, status = "degraded", "unreachable", http.StatusServiceUnavailable
		}

		// The probe must never be answered from a cache. An intermediary that
		// held this for even a few seconds would report a dead server as
		// healthy for exactly as long as it mattered.
		c.Header("Cache-Control", "no-store")
		c.JSON(status, resp)
	}
}
