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

// Package connect is what Connect a machine asks of the server: whether the
// DNS record that lets machines find Activate on their own is there. The rest
// of that page is commands, filled in with the address from the settings.
package connect

import (
	"time"

	"github.com/goactivate/activate/services/connect"
	"github.com/goactivate/activate/services/settings"
)

// Handler serves the check.
type Handler struct {
	connect  *connect.Service
	settings *settings.Service
}

// NewHandler returns the handler.
func NewHandler(connectService *connect.Service, settingsService *settings.Service) *Handler {
	return &Handler{connect: connectService, settings: settingsService}
}

// dnsResponse is what a look at the record found.
type dnsResponse struct {
	// Domain is the domain looked in, from Settings › Server. Empty when none
	// is set, and nothing was looked up.
	Domain string `json:"domain"`
	// Name is the record looked up.
	Name string `json:"name"`
	// Found is true when the record exists. Leads is true when one of its
	// targets is Activate, at the address and port machines are told.
	Found   bool        `json:"found"`
	Leads   bool        `json:"leads"`
	Records []dnsRecord `json:"records"`
	// Problem says why the lookup could not say either way.
	Problem   string    `json:"problem"`
	CheckedAt time.Time `json:"checked_at"`
}

type dnsRecord struct {
	Target   string `json:"target"`
	Port     uint16 `json:"port"`
	Priority uint16 `json:"priority"`
	Weight   uint16 `json:"weight"`
	// Activate is true when the target is Activate.
	Activate bool `json:"activate"`
}
