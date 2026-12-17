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

// Package events tells the pages that something happened, as it happens, so
// they show it without being reloaded: a machine asked, or something was
// changed from another browser.
package events

import (
	"time"

	"github.com/goactivate/activate/services/events"
)

// heartbeat is how often a quiet stream sends a comment. A proxy between the
// browser and Activate may close a connection that says nothing for a minute
// or two, and the browser learns of a connection that died without a word
// only when it next writes to it, which an event stream never does. A
// comment every half minute keeps both from happening.
const heartbeat = 30 * time.Second

// reconnect is how long a browser waits to open the stream again once it has
// closed, in milliseconds. It is the "Trying again in 5 seconds" the pages
// show when they lose touch with Activate.
const reconnect = 5000

// Handler serves the stream.
type Handler struct {
	broker    *events.Broker
	stopping  <-chan struct{}
	heartbeat time.Duration
}

// NewHandler returns the handler. stopping closes when the server begins to
// stop: an open stream would otherwise keep its connection busy, and the
// server would wait out its whole shutdown timeout for streams that are never
// going to end on their own.
func NewHandler(broker *events.Broker, stopping <-chan struct{}) *Handler {
	return &Handler{broker: broker, stopping: stopping, heartbeat: heartbeat}
}

// message is the data of an event. The event's name says what happened; the
// data says only when. A page that wants the details asks for them the
// ordinary way (services/events says why).
type message struct {
	At time.Time `json:"at"`
}
