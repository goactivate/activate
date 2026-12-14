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

package wire

import (
	"encoding/binary"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// RequestSize is the fixed on-the-wire size of a KMS activation request. It is
// not negotiable: v5/v6 clients encrypt exactly 16 (salt) + 234 bytes, which
// PKCS#7-pads to the 256-byte payload those versions always carry.
const RequestSize = 234

// MachineNameSize is the fixed-width region holding the UTF-16LE machine name.
const MachineNameSize = 126

// LicenseStatus is the client's current activation state.
type LicenseStatus uint32

const (
	StatusUnlicensed LicenseStatus = iota
	StatusLicensed
	StatusOOBGrace
	StatusOOTGrace
	StatusNonGenuineGrace
	StatusNotification
	StatusExtendedGrace
)

var licenseStatusNames = map[LicenseStatus]string{
	StatusUnlicensed:      "Unlicensed",
	StatusLicensed:        "Activated",
	StatusOOBGrace:        "Grace Period",
	StatusOOTGrace:        "Out-of-Tolerance Grace Period",
	StatusNonGenuineGrace: "Non-Genuine Grace Period",
	StatusNotification:    "Notifications Mode",
	StatusExtendedGrace:   "Extended Grace Period",
}

func (s LicenseStatus) String() string {
	if name, ok := licenseStatusNames[s]; ok {
		return name
	}
	return "Unknown"
}

// Request is a decoded KMS activation request.
type Request struct {
	VersionMinor uint16
	VersionMajor uint16

	IsClientVM    uint32
	LicenseStatus LicenseStatus
	GraceTime     uint32

	// ApplicationID identifies the product family (Windows, Office, ...).
	// SKUID identifies the specific edition. KMSCountedID selects which
	// activation group the client belongs to and drives ePID generation.
	ApplicationID uuid.UUID
	SKUID         uuid.UUID
	KMSCountedID  uuid.UUID

	ClientMachineID uuid.UUID

	// RequiredClientCount is the activation threshold this product demands —
	// 25 for desktop SKUs, 5 for servers. The response must report at least
	// this many clients or the client refuses to activate.
	RequiredClientCount uint32

	RequestTime             uint64
	PreviousClientMachineID uuid.UUID
	MachineName             string
}

// RequestTimeUTC returns the request timestamp as a Go time.
func (r *Request) RequestTimeUTC() time.Time {
	return FiletimeToTime(r.RequestTime)
}

// DecodeRequest parses a KMS request from its fixed-layout binary form.
func DecodeRequest(b []byte) (*Request, error) {
	if len(b) < RequestSize {
		return nil, fmt.Errorf("wire: request is %d bytes, need at least %d", len(b), RequestSize)
	}

	r := &Request{
		VersionMinor:            binary.LittleEndian.Uint16(b[0:]),
		VersionMajor:            binary.LittleEndian.Uint16(b[2:]),
		IsClientVM:              binary.LittleEndian.Uint32(b[4:]),
		LicenseStatus:           LicenseStatus(binary.LittleEndian.Uint32(b[8:])),
		GraceTime:               binary.LittleEndian.Uint32(b[12:]),
		ApplicationID:           UUIDFromLE(b[16:32]),
		SKUID:                   UUIDFromLE(b[32:48]),
		KMSCountedID:            UUIDFromLE(b[48:64]),
		ClientMachineID:         UUIDFromLE(b[64:80]),
		RequiredClientCount:     binary.LittleEndian.Uint32(b[80:]),
		RequestTime:             binary.LittleEndian.Uint64(b[84:]),
		PreviousClientMachineID: UUIDFromLE(b[92:108]),
		MachineName:             DecodeUTF16(b[108:RequestSize]),
	}

	return r, nil
}

// Encode serialises the request. Used by the test client; the server only
// decodes.
func (r *Request) Encode() []byte {
	b := make([]byte, RequestSize)

	binary.LittleEndian.PutUint16(b[0:], r.VersionMinor)
	binary.LittleEndian.PutUint16(b[2:], r.VersionMajor)
	binary.LittleEndian.PutUint32(b[4:], r.IsClientVM)
	binary.LittleEndian.PutUint32(b[8:], uint32(r.LicenseStatus))
	binary.LittleEndian.PutUint32(b[12:], r.GraceTime)
	copy(b[16:], UUIDToLE(r.ApplicationID))
	copy(b[32:], UUIDToLE(r.SKUID))
	copy(b[48:], UUIDToLE(r.KMSCountedID))
	copy(b[64:], UUIDToLE(r.ClientMachineID))
	binary.LittleEndian.PutUint32(b[80:], r.RequiredClientCount)
	binary.LittleEndian.PutUint64(b[84:], r.RequestTime)
	copy(b[92:], UUIDToLE(r.PreviousClientMachineID))

	// Over-long names are truncated on a code-unit boundary; the field is
	// fixed-width and the remainder stays zero-filled.
	name := EncodeUTF16(r.MachineName)
	if len(name) > MachineNameSize {
		name = name[:MachineNameSize]
	}
	copy(b[108:], name)

	return b
}
