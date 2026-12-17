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

package connect

import (
	"github.com/gin-gonic/gin"

	"github.com/goactivate/activate/middlewares/response"
)

// GetDNS looks up the record Windows and Office look for in the domain set on
// Settings › Server, and answers what it found. A lookup that fails is an
// answer too, with the problem in it, rather than an error: the page says what
// went wrong in its own place.
func (h *Handler) GetDNS(c *gin.Context) {
	set := h.settings.Get()
	check := h.connect.CheckDNS(c.Request.Context(), set.Domain, set.Address, set.Port)

	out := dnsResponse{
		Domain:    set.Domain,
		Name:      check.Name,
		Found:     check.Found(),
		Records:   make([]dnsRecord, 0, len(check.Records)),
		Problem:   check.Problem,
		CheckedAt: check.CheckedAt,
	}
	for _, r := range check.Records {
		out.Records = append(out.Records, dnsRecord{Target: r.Target, Port: r.Port, Priority: r.Priority, Weight: r.Weight, Activate: r.Activate})
		out.Leads = out.Leads || r.Activate
	}
	response.OK(c, out)
}
