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
	"strconv"
	"strings"

	"github.com/goactivate/activate/services/productdb"
)

// Identity is what a KMS host is: an ePID for each application, and a hardware
// id. A real host has one and keeps it, so Activate makes one on its first start
// and keeps it in its database, rather than inventing a new one for every
// request.
type Identity struct {
	EPIDWindows    string
	EPIDOffice     string
	EPIDOffice2010 string
	HWID           []byte
}

// NewIdentity makes a new identity whose ePIDs carry the given language, each
// made from the host key a real host would have for that application.
func NewIdentity(db *productdb.DB, lcid int) Identity {
	return Identity{
		EPIDWindows:    GenerateEPID(db.HostKey(AppWindows), lcid),
		EPIDOffice:     GenerateEPID(db.HostKey(AppOffice), lcid),
		EPIDOffice2010: GenerateEPID(db.HostKey(AppOffice2010), lcid),
		HWID:           RandomHWID(),
	}
}

// WithLCID returns the ePID with its language field changed, and everything
// else kept. A host that changes its language is the same host; making a new
// identity for it would show every machine a different host at its next
// renewal for no reason.
func WithLCID(epid string, lcid int) string {
	parts := strings.Split(epid, "-")
	// platform, group, key id (two parts), channel, language, build, date
	if len(parts) != 8 {
		return epid
	}
	parts[5] = strconv.Itoa(lcid)
	return strings.Join(parts, "-")
}

// LCIDOf returns an ePID's language, or zero when it has none.
func LCIDOf(epid string) int {
	parts := strings.Split(epid, "-")
	if len(parts) != 8 {
		return 0
	}
	n, err := strconv.Atoi(parts[5])
	if err != nil {
		return 0
	}
	return n
}
