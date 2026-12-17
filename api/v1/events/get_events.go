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

package events

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// GetEvents streams events to a page, as server-sent events, until the page
// goes away or the server stops. Each event is named for its kind, "request"
// or "changed", and carries when it happened.
//
// This is the one handler that writes its own body: an event stream is not a
// JSON response, and the response package has no shape for one.
func (h *Handler) GetEvents(c *gin.Context) {
	// The server's write timeout is for a response that ends. This one is
	// meant not to, so it is lifted for this response alone. Without it, the
	// server cuts every stream off when the timeout comes round, and the page
	// says it lost touch once a minute.
	_ = http.NewResponseController(c.Writer).SetWriteDeadline(time.Time{})

	stream, unsubscribe := h.broker.Subscribe()
	defer unsubscribe()

	w := c.Writer
	header := w.Header()
	header.Set("Content-Type", "text/event-stream")
	// A proxy that buffers the response holds every event back until the
	// buffer fills, which for a stream this sparse is never. nginx reads this
	// header; the rest of the policy is the API's no-store.
	header.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	if !send(w, fmt.Sprintf("retry: %d\n\n", reconnect)) {
		return
	}

	beat := time.NewTicker(h.heartbeat)
	defer beat.Stop()
	for {
		select {
		case <-c.Request.Context().Done():
			return
		case <-h.stopping:
			return
		case e, open := <-stream:
			if !open {
				return
			}
			data, err := json.Marshal(message{At: e.At})
			if err != nil {
				return
			}
			if !send(w, fmt.Sprintf("event: %s\ndata: %s\n\n", e.Kind, data)) {
				return
			}
		case <-beat.C:
			if !send(w, ": still here\n\n") {
				return
			}
		}
	}
}

// send writes text and flushes it to the browser at once, and reports whether
// the browser is still there to take it.
func send(w gin.ResponseWriter, text string) bool {
	if _, err := w.WriteString(text); err != nil {
		return false
	}
	w.Flush()
	return true
}
