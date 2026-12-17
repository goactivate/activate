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

// Package v1 is version 1 of the API, the one the web interface is built on.
//
// This file is the map of the version: which resources make it up, and the
// one tier they are all on. Each resource registers its own paths.
package v1

import (
	"log/slog"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/goactivate/activate/api/v1/connect"
	"github.com/goactivate/activate/api/v1/data"
	"github.com/goactivate/activate/api/v1/events"
	"github.com/goactivate/activate/api/v1/machines"
	"github.com/goactivate/activate/api/v1/overview"
	"github.com/goactivate/activate/api/v1/products"
	"github.com/goactivate/activate/api/v1/requests"
	"github.com/goactivate/activate/api/v1/server"
	"github.com/goactivate/activate/api/v1/settings"
	"github.com/goactivate/activate/config"
	"github.com/goactivate/activate/middlewares"
	connectservice "github.com/goactivate/activate/services/connect"
	eventsservice "github.com/goactivate/activate/services/events"
	"github.com/goactivate/activate/services/kms"
	machinesservice "github.com/goactivate/activate/services/machines"
	productsservice "github.com/goactivate/activate/services/products"
	"github.com/goactivate/activate/services/selftest"
	settingsservice "github.com/goactivate/activate/services/settings"
)

// Deps is everything the version needs, constructed in main and passed down.
type Deps struct {
	Config config.Config
	Log    *slog.Logger
	// Started is when the program started, for the overview's "Up 12 days".
	Started time.Time
	// Location is the zone the server keeps its calendar in: what today is,
	// and what the days of the chart are. It is time.Local, which TZ sets.
	Location *time.Location
	// Stopping closes when the server begins to stop, which ends the event
	// streams the pages hold open.
	Stopping <-chan struct{}

	KMS      *kms.Server
	Settings *settingsservice.Service
	Machines *machinesservice.Service
	Catalog  *productsservice.Catalog
	SelfTest *selftest.Tester
	Connect  *connectservice.Service
	Events   *eventsservice.Broker
}

// RegisterRoutes mounts the version on g.
//
// There is one tier, and every resource is on it. Activate has no sign-in: it
// runs inside a network, and anyone who can open its pages can reach its KMS
// port anyway. What the tier guards against is another website making a
// visitor's browser change something here (middlewares.CrossOrigin), and
// answers being kept where they go stale (middlewares.NoStore).
func RegisterRoutes(g *gin.RouterGroup, d Deps) {
	open := g.Group("", middlewares.NoStore(), middlewares.CrossOrigin())

	zone := zoneName(d.Location)
	server.RegisterRoutes(open, server.NewHandler(d.KMS, d.Settings, d.Machines, d.SelfTest, d.Config.App.Version, d.Started, zone))
	events.RegisterRoutes(open, events.NewHandler(d.Events, d.Stopping))
	overview.RegisterRoutes(open, overview.NewHandler(d.Machines, d.Catalog, d.Location))
	machines.RegisterRoutes(open, machines.NewHandler(d.Machines, d.Catalog, d.Location))
	requests.RegisterRoutes(open, requests.NewHandler(d.Machines, d.Settings, d.Catalog, d.Location))
	products.RegisterRoutes(open, products.NewHandler(d.Catalog, d.Machines, d.Settings))
	connect.RegisterRoutes(open, connect.NewHandler(d.Connect, d.Settings))
	settings.RegisterRoutes(open, settings.NewHandler(d.Settings, environment(d.Config, zone)))
	data.RegisterRoutes(open, data.NewHandler(d.Machines, d.Config.Database.Name, d.Location))
}

// zoneName is the IANA name of loc, for the pages to show times in the zone
// the server counts days in. Go calls the zone of a machine whose TZ is not
// set "Local", which names nothing a browser knows, so that one has no name:
// a page then shows times in the browser's own zone, which for Activate run
// on a desktop is the same one. In the container image, TZ names the zone,
// or it is UTC.
func zoneName(loc *time.Location) string {
	if loc == nil || loc.String() == "Local" {
		return ""
	}
	return loc.String()
}

// environment is the settings Settings › Server shows from the environment,
// as Activate is running with them.
func environment(cfg config.Config, zone string) []settings.EnvValue {
	return []settings.EnvValue{
		{Name: "KMS_ADDR", Value: cfg.Server.KMSAddr},
		{Name: "ADDR", Value: cfg.Server.Addr},
		{Name: "DB_NAME", Value: cfg.Database.Name},
		{Name: "LOG_LEVEL", Value: strings.ToLower(cfg.App.LogLevel.String())},
		{Name: "TZ", Value: zone},
	}
}
