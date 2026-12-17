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

package api_test

import (
	"bufio"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// A page's stream says when something happens, outlives the server's write
// timeout, and ends when the server begins to stop.
func TestEvents(t *testing.T) {
	s := newStack(t)
	srv := httptest.NewUnstartedServer(s.engine)
	// Shorter than the wait below: a stream still open after it shows the
	// timeout was lifted for the stream.
	srv.Config.WriteTimeout = 200 * time.Millisecond
	srv.Start()
	t.Cleanup(srv.Close)

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, srv.URL+"/api/v1/events", nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK || res.Header.Get("Content-Type") != "text/event-stream" {
		t.Fatalf("events = %d %v", res.StatusCode, res.Header)
	}

	lines := make(chan string)
	go func() {
		defer close(lines)
		scan := bufio.NewScanner(res.Body)
		for scan.Scan() {
			lines <- scan.Text()
		}
	}()
	next := func() (string, bool) {
		t.Helper()
		select {
		case line, open := <-lines:
			return line, open
		case <-time.After(5 * time.Second):
			t.Fatal("the stream said nothing for five seconds")
			return "", false
		}
	}

	if line, _ := next(); line != "retry: 5000" {
		t.Fatalf("first line = %q", line)
	}
	_, _ = next() // the blank line that ends it

	time.Sleep(400 * time.Millisecond)
	s.write(windowsAsks("DESKTOP-01", time.Now().UTC(), 0))
	if line, _ := next(); line != "event: request" {
		t.Fatalf("event = %q", line)
	}
	if line, _ := next(); !strings.HasPrefix(line, `data: {"at":"`) {
		t.Fatalf("data = %q", line)
	}
	_, _ = next()

	close(s.stopping)
	for {
		if _, open := next(); !open {
			break
		}
	}
}
