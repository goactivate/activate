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

package data

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/goactivate/activate/middlewares/response"
)

// GetBackup answers a copy of the whole database, taken while Activate runs,
// as a file to save. To restore it, Activate is stopped and the copy put in
// place of the database.
func (h *Handler) GetBackup(c *gin.Context) {
	path, done, err := h.machines.Backup(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	defer done()

	f, err := os.Open(path) // #nosec G304 -- the path is the temporary file Backup made, not anything a client sent
	if err != nil {
		response.Fail(c, fmt.Errorf("open the backup: %w", err))
		return
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		response.Fail(c, fmt.Errorf("measure the backup: %w", err))
		return
	}

	// With its length, a browser shows how far the download has got.
	c.Header("Content-Length", strconv.FormatInt(info.Size(), 10))
	name := "activate-" + time.Now().In(h.loc).Format(time.DateOnly) + ".db"
	d := response.Attachment(c, name, "application/vnd.sqlite3")
	if _, err := io.Copy(d, f); err != nil {
		d.Fail(err)
	}
}
