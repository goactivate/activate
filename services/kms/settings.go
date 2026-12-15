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

package kms

import (
	"crypto/rand"

	"github.com/google/uuid"
)

// Defaults are what a genuine KMS host tells its clients.
const (
	DefaultPort = 1688

	// DefaultActivationInterval is how often, in minutes, a client that could
	// not activate tries again. DefaultRenewalInterval is how long a client
	// waits, in minutes, before it renews an activation it has: 7 days.
	DefaultActivationInterval = 120
	DefaultRenewalInterval    = 7 * 24 * 60

	// DefaultLCID is en-US. It only changes the language field of an ePID.
	DefaultLCID = 1033
)

// The three applications a KMS host answers for. A request names one of them,
// and the host gives each its own ePID, so the identity is kept per application.
var (
	AppWindows    = uuid.MustParse("55c92734-d682-4d71-983e-d6ec3f16059f")
	AppOffice2010 = uuid.MustParse("59a52881-a989-479d-af46-f275c6370663")
	AppOffice     = uuid.MustParse("0ff1ce15-a989-479d-af46-f275c6370663")
)

// Settings is how the server answers. The handler reads them afresh for every
// request, so a change made on the settings page applies to the very next
// request, with no restart.
type Settings struct {
	// EPIDWindows, EPIDOffice and EPIDOffice2010 are the host's ePIDs, one for
	// each application. An empty one is made up afresh for every request, which
	// a real host never does.
	EPIDWindows    string
	EPIDOffice     string
	EPIDOffice2010 string

	// HWID is the 8-byte hardware id reported to v6 clients.
	HWID []byte

	// ClientCount, when above zero, is the count reported whatever a client
	// asks for. Zero reports twice what each product needs, which is what a
	// healthy real host looks like.
	ClientCount int

	// ActivationInterval and RenewalInterval are in minutes.
	ActivationInterval int
	RenewalInterval    int
}

// SettingsSource returns the settings to answer the next request with.
type SettingsSource func() Settings

// DefaultSettings answers with Windows' own intervals, a fresh ePID for every
// request and a random hardware id. The server proper always passes the kept
// identity from its database; these exist for tests and the self-test client.
func DefaultSettings() Settings {
	return Settings{
		HWID:               RandomHWID(),
		ActivationInterval: DefaultActivationInterval,
		RenewalInterval:    DefaultRenewalInterval,
	}
}

// epidFor returns the kept ePID for a request's application, or "" when there
// is none and one must be made up.
func (s Settings) epidFor(app uuid.UUID) string {
	switch app {
	case AppOffice2010:
		return s.EPIDOffice2010
	case AppOffice:
		return s.EPIDOffice
	default:
		return s.EPIDWindows
	}
}

// withDefaults fills in anything zero, so a partly filled Settings still answers
// in a way every client accepts.
func (s Settings) withDefaults() Settings {
	if s.ActivationInterval <= 0 {
		s.ActivationInterval = DefaultActivationInterval
	}
	if s.RenewalInterval <= 0 {
		s.RenewalInterval = DefaultRenewalInterval
	}
	if len(s.HWID) != hwidSize {
		s.HWID = RandomHWID()
	}
	return s
}

// RandomHWID makes an 8-byte hardware id.
func RandomHWID() []byte {
	b := make([]byte, hwidSize)
	// crypto/rand does not fail on any platform Activate runs on; if it ever
	// did, a fixed id would still activate every client.
	if _, err := rand.Read(b); err != nil {
		return []byte{0x36, 0x4F, 0x46, 0x3A, 0x88, 0x63, 0xD3, 0x5F}
	}
	return b
}
