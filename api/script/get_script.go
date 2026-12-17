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

package script

import (
	"bytes"
	"fmt"
	"net"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/goactivate/activate/apierr"
	"github.com/goactivate/activate/middlewares/response"
	"github.com/goactivate/activate/services/kms"
)

// hostname is what a machine's name or a DNS name may be. The address the
// script is filled in with goes between quotes in code that runs as
// administrator, so anything else is refused rather than escaped.
var hostname = regexp.MustCompile(`^(?i)[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?(\.[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)*\.?$`)

// quoted is s made safe between single quotes in PowerShell, where a quote is
// written twice. PowerShell takes the typographic single quotes for quotes
// too, so they are written as plain ones first.
var quoted = strings.NewReplacer("'", "''", "\u2018", "''", "\u2019", "''", "\u201a", "''", "\u201b", "''")

// minutesADay turns the renewal interval, kept in minutes, into days.
const minutesADay = 24 * 60

// GetScript answers the script, filled in with where machines reach
// Activate, as Settings › Server has it, and the keys of every product.
//
// Before an address is set, the script uses the name it was fetched by: the
// machine running it reached Activate by that name a moment ago. Its body is
// a script, not JSON, so this is one of the few handlers that writes its own.
func (h *Handler) GetScript(c *gin.Context) {
	set := h.settings.Get()
	requested, _, err := net.SplitHostPort(c.Request.Host)
	if err != nil {
		requested = c.Request.Host
	}
	requested = strings.Trim(requested, "[]")

	host := set.Address
	if host == "" {
		host = requested
	}
	if !validHost(host) {
		response.Fail(c, apierr.Conflict("set the address machines reach Activate by, on Settings › Server, for the script to point them at"))
		return
	}

	base := ""
	if validHost(requested) {
		base = "http://" + c.Request.Host
	}
	f := fill{
		Host: host, Port: set.Port, Address: address(host, set.Port), TellPort: set.Port != kms.DefaultPort,
		Base: base, RenewalDays: set.RenewalInterval / minutesADay,
	}
	for _, p := range h.catalog.All() {
		f.Products = append(f.Products, product{SKUID: p.SKUID.String(), Name: quoted.Replace(p.Name), Key: p.Key})
	}

	var out bytes.Buffer
	if err := page.Execute(&out, f); err != nil {
		response.Fail(c, fmt.Errorf("fill in the script: %w", err))
		return
	}
	// It carries the settings as they are now, so it is never kept.
	c.Header("Cache-Control", "no-store")
	c.Data(http.StatusOK, "text/plain; charset=utf-8", out.Bytes())
}

// address is host and port as people write them, and as the pages do: the
// host alone on port 1688, which a machine told no port asks on. An IPv6
// address keeps its port, as slmgr takes one only as [address]:port.
func address(host string, port int) string {
	if port == kms.DefaultPort && !strings.Contains(host, ":") {
		return host
	}
	return net.JoinHostPort(host, strconv.Itoa(port))
}

// validHost reports whether host is a name or an IP address, and nothing that
// could end the quotes it is put between.
func validHost(host string) bool {
	return host != "" && (net.ParseIP(host) != nil || hostname.MatchString(host))
}
