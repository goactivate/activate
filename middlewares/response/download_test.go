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

package response_test

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/goactivate/activate/apierr"
	"github.com/goactivate/activate/middlewares/response"
)

func downloadServer(t *testing.T, handler gin.HandlerFunc) *httptest.Server {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/file", handler)
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return srv
}

// fetched is what a fetch got: the status and headers, and the body, or the
// error reading it ended with.
type fetched struct {
	status int
	header http.Header
	body   []byte
	err    error
}

func fetch(t *testing.T, url string) fetched {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	body, err := io.ReadAll(res.Body)
	return fetched{status: res.StatusCode, header: res.Header, body: body, err: err}
}

// A file is sent as a download, under its name.
func TestDownload(t *testing.T) {
	srv := downloadServer(t, func(c *gin.Context) {
		d := response.Attachment(c, "activate-machines 2026-12-17.csv", "text/csv; charset=utf-8")
		_, _ = io.WriteString(d, "machine\nDESKTOP-01\n")
	})
	res := fetch(t, srv.URL+"/file")
	if res.err != nil || string(res.body) != "machine\nDESKTOP-01\n" {
		t.Fatalf("body = %q, %v", res.body, res.err)
	}
	if got := res.header.Get("Content-Disposition"); got != `attachment; filename="activate-machines 2026-12-17.csv"` {
		t.Errorf("Content-Disposition = %q", got)
	}
	if got := res.header.Get("Content-Type"); got != "text/csv; charset=utf-8" {
		t.Errorf("Content-Type = %q", got)
	}
}

// A download that fails before it starts is an error like any other, in JSON
// and not saved to disk.
func TestDownloadThatFailsBeforeItStarts(t *testing.T) {
	srv := downloadServer(t, func(c *gin.Context) {
		d := response.Attachment(c, "machines.csv", "text/csv; charset=utf-8")
		d.Fail(apierr.Unavailable("the database is busy"))
	})
	res := fetch(t, srv.URL+"/file")
	if res.err != nil {
		t.Fatal(res.err)
	}
	var e response.ErrorBody
	if res.status != http.StatusServiceUnavailable || json.Unmarshal(res.body, &e) != nil || e.Code != "unavailable" {
		t.Fatalf("= %d %s", res.status, res.body)
	}
	if res.header.Get("Content-Disposition") != "" {
		t.Error("the error was sent as a file to save")
	}
}

// A download that fails part of the way through is cut off, so the browser
// knows the file is not whole.
func TestDownloadThatFailsPartWay(t *testing.T) {
	srv := downloadServer(t, func(c *gin.Context) {
		d := response.Attachment(c, "requests.csv", "text/csv; charset=utf-8")
		_, _ = io.WriteString(d, "time,machine\n")
		c.Writer.Flush()
		d.Fail(errors.New("the second batch could not be read"))
	})
	if res := fetch(t, srv.URL+"/file"); res.err == nil {
		t.Fatalf("the cut-off file read as whole: %q", res.body)
	}
}
