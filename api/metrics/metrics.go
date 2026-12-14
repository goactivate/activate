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

// Package metrics exposes Prometheus metrics for the HTTP surface.
package metrics

import (
	"crypto/subtle"
	"runtime"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/goactivate/activate/apierr"
	"github.com/goactivate/activate/middlewares/response"
)

// Registry holds this server's metrics and the handler that serves them.
//
// A private registry rather than prometheus.DefaultRegisterer, so that a test
// can build a second server without the two colliding on duplicate metric
// registration — which is a panic, not an error.
type Registry struct {
	registry  *prometheus.Registry
	requests  *prometheus.CounterVec
	duration  *prometheus.HistogramVec
	inFlight  prometheus.Gauge
	buildInfo *prometheus.GaugeVec
}

// NewRegistry builds the metrics for one server instance.
func NewRegistry(version string) *Registry {
	reg := prometheus.NewRegistry()

	m := &Registry{
		registry: reg,
		requests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "activate_http_requests_total",
			Help: "Total HTTP requests, by method, route and status.",
		}, []string{"method", "route", "status"}),
		duration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name: "activate_http_request_duration_seconds",
			Help: "HTTP request duration, by method and route.",
			// The default buckets top out at 10s, which is fine for an API and
			// wrong for a server that also hands out kernels and initrds. The
			// extra buckets are what make a slow transfer visible rather than
			// lumped into +Inf.
			Buckets: []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10, 30, 60, 120},
		}, []string{"method", "route"}),
		inFlight: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "activate_http_requests_in_flight",
			Help: "HTTP requests currently being served.",
		}),
		buildInfo: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "activate_build_info",
			Help: "Build information. Always 1; the version is in the label.",
		}, []string{"version", "goversion"}),
	}

	reg.MustRegister(m.requests, m.duration, m.inFlight, m.buildInfo)
	m.buildInfo.WithLabelValues(version, runtime.Version()).Set(1)
	return m
}

// Middleware records every request.
//
// It is installed outside Recovery, so that a request whose handler panicked is
// still counted — with the 500 that Recovery wrote. Inside, the deferred
// observation would run while the panic was still unwinding and record the
// status as 200.
func (m *Registry) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		m.inFlight.Inc()
		defer m.inFlight.Dec()

		c.Next()

		// The matched route, never the raw path: a label whose value is a
		// system ID produces one time series per system, which is how a metrics
		// backend is brought down by a monitoring change.
		route := c.FullPath()
		if route == "" {
			route = "unmatched"
		}

		m.requests.WithLabelValues(c.Request.Method, route, strconv.Itoa(c.Writer.Status())).Inc()
		m.duration.WithLabelValues(c.Request.Method, route).Observe(time.Since(start).Seconds())
	}
}

// Handler serves the metrics in the Prometheus text format.
func (m *Registry) Handler() gin.HandlerFunc {
	h := promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{})
	return func(c *gin.Context) { h.ServeHTTP(c.Writer, c.Request) }
}

// RequireToken gates /metrics behind a bearer token when one is configured.
//
// An empty token leaves the endpoint open, which is the right default for a
// server bound to localhost and the reason config warns about it in production.
func RequireToken(token string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if token == "" {
			c.Next()
			return
		}
		presented := c.GetHeader("Authorization")
		const prefix = "Bearer "
		if len(presented) > len(prefix) && presented[:len(prefix)] == prefix {
			presented = presented[len(prefix):]
		}
		// Constant-time, so the comparison cannot be turned into an oracle for
		// guessing the token one byte at a time.
		if subtle.ConstantTimeCompare([]byte(presented), []byte(token)) != 1 {
			response.Fail(c, apierr.Unauthorized("metrics token required"))
			return
		}
		c.Next()
	}
}
