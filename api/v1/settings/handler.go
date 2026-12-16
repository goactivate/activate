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

// Package settings is Settings: how machines reach Activate and what they are
// told, its identity, what it keeps, and what comes from its environment.
// Everything saved here applies to the next request, with no restart.
package settings

import (
	"github.com/goactivate/activate/services/settings"
)

// Handler serves the settings.
type Handler struct {
	settings    *settings.Service
	environment []EnvValue
}

// EnvValue is a setting that comes from the environment Activate was started
// in, shown on Settings › Server but not changed there: changing one means
// restarting Activate.
type EnvValue struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// NewHandler returns the handler, showing environment as the settings from
// the environment.
func NewHandler(settingsService *settings.Service, environment []EnvValue) *Handler {
	return &Handler{settings: settingsService, environment: environment}
}

// settingsResponse is every setting, with the choices the forms offer.
type settingsResponse struct {
	Server      serverSettings `json:"server"`
	Identity    identity       `json:"identity"`
	Data        dataSettings   `json:"data"`
	Choices     choices        `json:"choices"`
	Environment []EnvValue     `json:"environment"`
}

// serverSettings is Settings › Server's form, and what saving it sends.
type serverSettings struct {
	// Address, Port and Domain are how machines reach Activate.
	Address string `json:"address"`
	Port    int    `json:"port"`
	Domain  string `json:"domain"`
	// LCID is the language in the ePIDs.
	LCID int `json:"lcid"`
	// RenewalDays and RetryHours are what machines are told: when to renew,
	// and when to try again if not yet activated.
	RenewalDays int `json:"renewal_days"`
	RetryHours  int `json:"retry_hours"`
	// ClientCount is zero for always enough, and otherwise the count
	// reported, whatever is asked.
	ClientCount int `json:"client_count"`
}

// identity is what Activate tells machines it is.
type identity struct {
	EPIDWindows    string `json:"epid_windows"`
	EPIDOffice     string `json:"epid_office"`
	EPIDOffice2010 string `json:"epid_office2010"`
	HWID           string `json:"hwid"`
}

// dataSettings is Settings › Data's form, and what saving it sends.
type dataSettings struct {
	KeepRequestsDays int    `json:"keep_requests_days"`
	ForgetMachines   string `json:"forget_machines"`
}

// choices are what the forms offer to choose from.
type choices struct {
	Languages    []language `json:"languages"`
	KeepRequests []int      `json:"keep_requests"`
	Forget       []string   `json:"forget"`
}

type language struct {
	LCID int    `json:"lcid"`
	Name string `json:"name"`
}

// minutesADay and minutesAnHour turn the intervals, kept in minutes as the
// protocol carries them, into the days and hours the form asks in. The form
// saves only whole days and hours, so the division is exact.
const (
	minutesADay   = 24 * 60
	minutesAnHour = 60
)

// current is every setting as it stands.
func (h *Handler) current() settingsResponse {
	row := h.settings.Get()
	out := settingsResponse{
		Server: serverSettings{
			Address:     row.Address,
			Port:        row.Port,
			Domain:      row.Domain,
			LCID:        row.LCID,
			RenewalDays: row.RenewalInterval / minutesADay,
			RetryHours:  row.ActivationInterval / minutesAnHour,
			ClientCount: row.ClientCount,
		},
		Identity: identity{
			EPIDWindows:    row.EPIDWindows,
			EPIDOffice:     row.EPIDOffice,
			EPIDOffice2010: row.EPIDOffice2010,
			HWID:           row.HWID,
		},
		Data: dataSettings{
			KeepRequestsDays: row.KeepRequestsDays,
			ForgetMachines:   row.ForgetMachines,
		},
		Choices: choices{
			KeepRequests: settings.KeepRequestsChoices,
			Forget:       settings.ForgetChoices,
		},
		Environment: h.environment,
	}
	for _, l := range settings.Languages {
		out.Choices.Languages = append(out.Choices.Languages, language{LCID: l.LCID, Name: l.Name})
	}
	return out
}
