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

// Package machines owns what machines have asked: the machines, the products
// each has activated, and every request, answered or not.
//
// The three tables are one package because a request is written to all three
// at once: the request itself, the machine it came from and the product it was
// for. Splitting them would put that one transaction across packages, which is
// the thing the rule that services own their tables exists to prevent.
package machines

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"

	"github.com/goactivate/activate/services/events"
	"github.com/goactivate/activate/services/kms"
	"github.com/goactivate/activate/services/products"
)

// queueSize is how many requests may wait to be written down. Machines ask a
// few at a time, at most a few a second on a large network; this is room for a
// burst while the database is busy with something else, such as a backup.
const queueSize = 1024

// Service owns the machines, machine_products and requests tables.
type Service struct {
	db      *gorm.DB
	log     *slog.Logger
	catalog *products.Catalog
	events  *events.Broker

	// The writer: Record hands exchanges to one goroutine, which writes them
	// down in the order they came.
	mu      sync.Mutex
	queue   chan kms.Exchange
	stopped chan struct{}
}

// New returns a service over gdb.
func New(gdb *gorm.DB, catalog *products.Catalog, broker *events.Broker, log *slog.Logger) *Service {
	if broker == nil {
		broker = events.New()
	}
	return &Service{
		db:      gdb,
		log:     log.With("component", "machines"),
		catalog: catalog,
		events:  broker,
	}
}

// Start begins writing requests down in the background.
//
// The KMS port answers first and writes down after, so that a database busy
// with a backup or a long query never keeps a machine waiting for its answer.
// One goroutine writes everything, in order, which also means two requests
// from the same new machine cannot race each other to create it.
func (s *Service) Start() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.queue != nil {
		return
	}
	s.queue = make(chan kms.Exchange, queueSize)
	s.stopped = make(chan struct{})

	queue, stopped := s.queue, s.stopped
	go func() {
		defer close(stopped)
		for e := range queue {
			// Its own context: a request already answered is written down
			// even while the server is shutting down.
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			if err := s.Write(ctx, e); err != nil {
				s.log.Error("could not write a request down",
					"machine", e.MachineName, "address", e.RemoteIP, "error", err)
			}
			cancel()
		}
	}()
}

// Stop writes down what is waiting and stops, bounded by ctx.
func (s *Service) Stop(ctx context.Context) error {
	s.mu.Lock()
	queue, stopped := s.queue, s.stopped
	s.queue = nil
	s.mu.Unlock()
	if queue == nil {
		return nil
	}
	close(queue)
	select {
	case <-stopped:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Record writes an exchange down: in the background once Start has been
// called, and before it returns otherwise. It satisfies kms.Recorder.
func (s *Service) Record(ctx context.Context, e kms.Exchange) {
	s.mu.Lock()
	queue := s.queue
	if queue != nil {
		select {
		case queue <- e:
			s.mu.Unlock()
			return
		default:
		}
	}
	s.mu.Unlock()

	if queue != nil {
		s.log.Warn("too many requests waiting to be written down; dropped one",
			"machine", e.MachineName, "address", e.RemoteIP)
		return
	}
	if err := s.Write(ctx, e); err != nil {
		s.log.Error("could not write a request down",
			"machine", e.MachineName, "address", e.RemoteIP, "error", err)
	}
}

// changed tells open pages that something changed.
func (s *Service) changed(kind string) {
	s.events.Publish(events.Event{Kind: kind})
}

// likePattern makes text safe to use inside a LIKE pattern, which is matched
// with ESCAPE '\', and wraps it to match anywhere.
func likePattern(text string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return "%" + r.Replace(strings.ToLower(strings.TrimSpace(text))) + "%"
}
