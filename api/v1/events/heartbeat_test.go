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
	"bufio"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/goactivate/activate/services/events"
)

// A quiet stream still says something now and then, so that a proxy does not
// close it and a dead connection is noticed.
func TestQuietStreamsBeat(t *testing.T) {
	gin.SetMode(gin.TestMode)
	stopping := make(chan struct{})
	h := NewHandler(events.New(), stopping)
	h.heartbeat = 10 * time.Millisecond
	r := gin.New()
	RegisterRoutes(r.Group(""), h)
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(stopping) })

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, srv.URL+"/events", nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	scan := bufio.NewScanner(res.Body)
	for scan.Scan() {
		if scan.Text() == ": still here" {
			return
		}
	}
	t.Fatalf("the stream ended without a heartbeat: %v", scan.Err())
}
