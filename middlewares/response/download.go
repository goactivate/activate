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

package response

import (
	"mime"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// downloadTime bounds sending a file. The server's write timeout is sized for
// a JSON answer, and a file of every request kept is far bigger: on a slow
// link it takes longer than that to send.
const downloadTime = 10 * time.Minute

// Download is a file being sent for the browser to save rather than show: a
// CSV, or a copy of the database.
//
// Nothing is sent until the first write. That is what lets a download that
// fails before it starts, because the query behind it failed, still be
// answered with an error in the usual shape, rather than with an error
// message saved to disk under the file's name.
type Download struct {
	c           *gin.Context
	filename    string
	contentType string
	started     bool
}

// Attachment returns a download named filename, of contentType, for the
// handler to write the file to.
func Attachment(c *gin.Context, filename, contentType string) *Download {
	return &Download{c: c, filename: filename, contentType: contentType}
}

// Write sends p, sending the headers that make the response a download first.
func (d *Download) Write(p []byte) (int, error) {
	if !d.started {
		d.started = true
		_ = http.NewResponseController(d.c.Writer).SetWriteDeadline(time.Now().Add(downloadTime))
		h := d.c.Writer.Header()
		h.Set("Content-Type", d.contentType)
		h.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": d.filename}))
		d.c.Status(http.StatusOK)
	}
	return d.c.Writer.Write(p)
}

// Fail answers err. Before anything of the file is sent, that is the usual
// error. After, the headers and part of the file have gone, and there is no
// saying what went wrong; closing the connection before the end of the file is
// how to say that something did. The browser then marks the download failed,
// where ending the response as usual would leave a file that looks whole and
// is not.
func (d *Download) Fail(err error) {
	if !d.started {
		Fail(d.c, err)
		return
	}
	loggerFrom(d.c).Error("download cut short", "file", d.filename, "error", err)
	// Gin refuses to hand over a connection it has written a body to, for
	// the sake of the websocket libraries that would misuse one, so the
	// connection is taken from the writer underneath it. Taken, it is closed
	// before the chunk that ends the response is sent.
	if conn, _, herr := http.NewResponseController(unwrapped(d.c.Writer)).Hijack(); herr == nil {
		_ = conn.Close()
	}
	d.c.Abort()
}

// unwrapped is the writer under gin's own.
func unwrapped(w gin.ResponseWriter) http.ResponseWriter {
	if u, ok := w.(interface{ Unwrap() http.ResponseWriter }); ok {
		return u.Unwrap()
	}
	return w
}
