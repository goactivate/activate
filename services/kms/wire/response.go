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

	"github.com/google/uuid"

	"github.com/goactivate/activate/services/kms/internal/sizes"
)

// Response is a KMS activation response.
type Response struct {
	VersionMinor uint16
	VersionMajor uint16

	// KMSEpid is the KMS host's extended PID, e.g.
	// "06401-00206-471-111111-03-1033-19041.0000-1932025".
	KMSEpid string

	ClientMachineID uuid.UUID
	ResponseTime    uint64

	// CurrentClientCount must be at least the request's RequiredClientCount
	// or the client treats activation as failed.
	CurrentClientCount uint32

	// Intervals are in minutes: how often the client re-checks in, and how
	// long activation survives without contact.
	VLActivationInterval uint32
	VLRenewalInterval    uint32
}

// Encode serialises the response. The ePID is written as UTF-16LE with a NUL
// terminator, and epidLen counts that terminator.
func (r *Response) Encode() []byte {
	epid := EncodeUTF16(r.KMSEpid)

	b := make([]byte, 0, 8+len(epid)+2+16+8+12)
	var scratch [8]byte

	binary.LittleEndian.PutUint16(scratch[:2], r.VersionMinor)
	b = append(b, scratch[:2]...)
	binary.LittleEndian.PutUint16(scratch[:2], r.VersionMajor)
	b = append(b, scratch[:2]...)

	binary.LittleEndian.PutUint32(scratch[:4], sizes.U32(len(epid)+2))
	b = append(b, scratch[:4]...)
	b = append(b, epid...)
	b = append(b, 0x00, 0x00)

	b = append(b, UUIDToLE(r.ClientMachineID)...)

	binary.LittleEndian.PutUint64(scratch[:8], r.ResponseTime)
	b = append(b, scratch[:8]...)

	binary.LittleEndian.PutUint32(scratch[:4], r.CurrentClientCount)
	b = append(b, scratch[:4]...)
	binary.LittleEndian.PutUint32(scratch[:4], r.VLActivationInterval)
	b = append(b, scratch[:4]...)
	binary.LittleEndian.PutUint32(scratch[:4], r.VLRenewalInterval)
	b = append(b, scratch[:4]...)

	return b
}

// DecodeResponse parses a response. Used by the test client to verify what the
// server produced; the server itself only encodes.
func DecodeResponse(b []byte) (*Response, error) {
	if len(b) < 8 {
		return nil, fmt.Errorf("wire: response is %d bytes, too short for a header", len(b))
	}

	r := &Response{
		VersionMinor: binary.LittleEndian.Uint16(b[0:]),
		VersionMajor: binary.LittleEndian.Uint16(b[2:]),
	}

	epidLen := int(binary.LittleEndian.Uint32(b[4:]))
	if epidLen < 2 || 8+epidLen > len(b) {
		return nil, fmt.Errorf("wire: ePID length %d does not fit in a %d byte response", epidLen, len(b))
	}

	// epidLen includes the two-byte NUL terminator.
	r.KMSEpid = DecodeUTF16(b[8 : 8+epidLen-2])

	rest := b[8+epidLen:]
	if len(rest) < 16+8+12 {
		return nil, fmt.Errorf("wire: response truncated after ePID, %d bytes remain", len(rest))
	}

	r.ClientMachineID = UUIDFromLE(rest[0:16])
	r.ResponseTime = binary.LittleEndian.Uint64(rest[16:])
	r.CurrentClientCount = binary.LittleEndian.Uint32(rest[24:])
	r.VLActivationInterval = binary.LittleEndian.Uint32(rest[28:])
	r.VLRenewalInterval = binary.LittleEndian.Uint32(rest[32:])

	return r, nil
}

// EncodedResponseLen reports how many bytes the leading response occupies, so a
// caller can find the fields that follow it. v6 packs several trailing fields
// after a variable-length response.
func EncodedResponseLen(b []byte) (int, error) {
	if len(b) < 8 {
		return 0, fmt.Errorf("wire: %d bytes is too short for a response header", len(b))
	}

	epidLen := int(binary.LittleEndian.Uint32(b[4:]))
	// versions(4) + epidLen field(4) + ePID + clientMachineId(16) +
	// responseTime(8) + three uint32 fields(12).
	total := 8 + epidLen + 16 + 8 + 12

	if epidLen < 2 || total > len(b) {
		return 0, fmt.Errorf("wire: ePID length %d does not fit in a %d byte response", epidLen, len(b))
	}
	return total, nil
}
