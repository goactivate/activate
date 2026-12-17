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

// Package events tells open pages that something happened, so that they can
// show it without being reloaded.
//
// It is a broker in memory and nothing more. An event says only that a request
// was recorded, never what it was: a page that wants the details asks for them
// the ordinary way, so there is one way to read the data and it is the one the
// tests cover. A subscriber that falls behind loses events rather than holding
// up the server, which is the right way round for a page that will catch up on
// its next refresh anyway.
package events

import (
	"sync"
	"time"
)

// Kinds of event.
const (
	// KindRequest is a request recorded on the KMS port.
	KindRequest = "request"
	// KindChanged is anything changed from the web interface: a note, a
	// forgotten machine, a setting.
	KindChanged = "changed"
)

// Event is something that happened.
type Event struct {
	Kind string
	At   time.Time
}

// buffer is how many events a subscriber may fall behind by before it starts to
// lose them.
const buffer = 16

// Broker passes events to whoever is subscribed. The zero value is not usable;
// use New.
type Broker struct {
	mu   sync.Mutex
	subs map[chan Event]struct{}
}

// New returns a broker with no subscribers.
func New() *Broker {
	return &Broker{subs: make(map[chan Event]struct{})}
}

// Subscribe returns a channel of events and a function that ends the
// subscription and closes the channel.
func (b *Broker) Subscribe() (<-chan Event, func()) {
	ch := make(chan Event, buffer)
	b.mu.Lock()
	b.subs[ch] = struct{}{}
	b.mu.Unlock()

	var once sync.Once
	return ch, func() {
		once.Do(func() {
			b.mu.Lock()
			delete(b.subs, ch)
			b.mu.Unlock()
			close(ch)
		})
	}
}

// Publish sends an event to every subscriber that has room for it.
func (b *Broker) Publish(e Event) {
	if e.At.IsZero() {
		e.At = time.Now().UTC()
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	for ch := range b.subs {
		select {
		case ch <- e:
		default:
		}
	}
}

// Subscribers returns how many subscriptions are open.
func (b *Broker) Subscribers() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.subs)
}
