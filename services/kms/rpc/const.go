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

// Package rpc implements the slice of MS-RPCE (DCE/RPC over TCP) that KMS
// activation uses: a bind handshake followed by a single opnum-0 request.
//
// This is deliberately not a general RPC stack. It parses the PDUs a Windows
// activation client actually sends and rejects everything else.
package rpc

import "github.com/google/uuid"

// PDU types.
const (
	TypeRequest  byte = 0
	TypeResponse byte = 2
	TypeFault    byte = 3
	TypeBind     byte = 11
	TypeBindAck  byte = 12
	TypeBindNak  byte = 13
)

// PDU flags.
const (
	FlagFirstFrag  byte = 0x01
	FlagLastFrag   byte = 0x02
	FlagMultiplex  byte = 0x10
	FlagObjectUUID byte = 0x80
)

// DataRepresentation is little-endian, ASCII and IEEE float.
const DataRepresentation uint32 = 0x10

// Header sizes.
const (
	HeaderSize         = 16
	RequestHeaderSize  = 24
	ResponseHeaderSize = 24
	CtxItemSize        = 44
	CtxItemResultSize  = 24
)

// AssocGroup is the association group id handed back in the bind_ack. The value
// is arbitrary but must be non-zero.
const AssocGroup uint32 = 0x1063BF3F

// Context negotiation results.
const (
	ResultAcceptance        uint16 = 0
	ResultProviderRejection uint16 = 2
	ResultNegotiateAck      uint16 = 3
)

var (
	// InterfaceUUID identifies the KMS activation interface, version 1.0.
	InterfaceUUID = uuid.MustParse("51c82175-844e-4750-b0d8-ec255555bc06")

	// NDR32 is the only transfer syntax this server accepts.
	NDR32 = uuid.MustParse("8a885d04-1ceb-11c9-9fe8-08002b104860")

	// NDR64 is offered by newer clients and rejected here; they fall back to
	// NDR32 without complaint.
	NDR64 = uuid.MustParse("71710533-beba-4937-8319-b5dbef9ccc36")

	// EmptyUUID is echoed back for any context that was not accepted.
	EmptyUUID = uuid.UUID{}
)

// btfnPrefix matches the bind-time feature negotiation pseudo-syntax. Only the
// leading 8 bytes are fixed — the remainder carries the requested feature bits,
// so this is matched by prefix rather than by whole-UUID equality.
var btfnPrefix = [8]byte{0x6c, 0xb7, 0x1c, 0x2c, 0x98, 0x12, 0x45, 0x40}

// isBindTimeFeatureNegotiation reports whether u is a BTFN pseudo-syntax.
func isBindTimeFeatureNegotiation(u uuid.UUID) bool {
	for i, b := range btfnPrefix {
		if u[i] != b {
			return false
		}
	}
	return true
}
