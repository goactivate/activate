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

package rpc

import (
	"encoding/binary"
	"fmt"
	"strconv"

	"github.com/google/uuid"

	"github.com/goactivate/activate/services/kms/internal/sizes"
	"github.com/goactivate/activate/services/kms/wire"
)

// CtxItem is one presentation context a client offers during bind: an abstract
// syntax (the interface) paired with a transfer syntax (the encoding).
type CtxItem struct {
	ContextID          uint16
	TransItems         byte
	AbstractSyntaxUUID uuid.UUID
	AbstractSyntaxVer  uint32
	TransferSyntaxUUID uuid.UUID
	TransferSyntaxVer  uint32
}

// Bind is a decoded bind PDU body.
type Bind struct {
	MaxTFrag   uint16
	MaxRFrag   uint16
	AssocGroup uint32
	CtxItems   []CtxItem
}

// DecodeBind parses a bind PDU.
func DecodeBind(b []byte) (*Bind, error) {
	const bodyStart = HeaderSize
	if len(b) < bodyStart+12 {
		return nil, fmt.Errorf("rpc: %d bytes is too short for a bind PDU", len(b))
	}

	bind := &Bind{
		MaxTFrag:   binary.LittleEndian.Uint16(b[bodyStart:]),
		MaxRFrag:   binary.LittleEndian.Uint16(b[bodyStart+2:]),
		AssocGroup: binary.LittleEndian.Uint32(b[bodyStart+4:]),
	}

	ctxNum := int(b[bodyStart+8])
	items := b[bodyStart+12:]

	if len(items) < ctxNum*CtxItemSize {
		return nil, fmt.Errorf("rpc: bind claims %d context items but only %d bytes follow", ctxNum, len(items))
	}

	bind.CtxItems = make([]CtxItem, 0, ctxNum)
	for i := 0; i < ctxNum; i++ {
		it := items[i*CtxItemSize:]
		bind.CtxItems = append(bind.CtxItems, CtxItem{
			ContextID:          binary.LittleEndian.Uint16(it[0:]),
			TransItems:         it[2],
			AbstractSyntaxUUID: wire.UUIDFromLE(it[4:20]),
			AbstractSyntaxVer:  binary.LittleEndian.Uint32(it[20:]),
			TransferSyntaxUUID: wire.UUIDFromLE(it[24:40]),
			TransferSyntaxVer:  binary.LittleEndian.Uint32(it[40:]),
		})
	}

	return bind, nil
}

// ctxResult decides how to answer one offered presentation context.
//
// Only NDR32 is accepted. NDR64 and bind-time feature negotiation are declined
// so the client falls back to NDR32, which is what this server speaks.
func ctxResult(item CtxItem) (result, reason uint16, syntax uuid.UUID, ver uint32) {
	switch {
	case item.TransferSyntaxUUID == NDR32:
		return ResultAcceptance, 0, NDR32, 2
	case item.TransferSyntaxUUID == NDR64:
		return ResultProviderRejection, ResultProviderRejection, EmptyUUID, 0
	case isBindTimeFeatureNegotiation(item.TransferSyntaxUUID):
		return ResultNegotiateAck, ResultNegotiateAck, EmptyUUID, 0
	default:
		// Unknown syntax. Declining it, rather than failing the bind, keeps the
		// handshake alive so a client offering an unexpected extra context still
		// binds.
		return ResultProviderRejection, ResultProviderRejection, EmptyUUID, 0
	}
}

// EncodeBindAck builds the bind_ack for a bind, echoing one result per offered
// context. port becomes the secondary address the client uses for subsequent
// calls.
func EncodeBindAck(hdr *Header, bind *Bind, port int) []byte {
	secondaryAddr := strconv.Itoa(port)
	// The address is NUL-terminated and its length includes the terminator.
	secondaryAddrLen := len(secondaryAddr) + 1

	// Everything up to and including SecondaryAddrLen is 26 bytes; the address
	// is then padded so the context results start 4-byte aligned.
	const preAddr = 26
	padLen := (4 - ((secondaryAddrLen + preAddr) % 4)) % 4

	total := preAddr + secondaryAddrLen + padLen + 4 + len(bind.CtxItems)*CtxItemResultSize
	b := make([]byte, total)

	h := Header{
		VerMajor:       hdr.VerMajor,
		VerMinor:       hdr.VerMinor,
		Type:           TypeBindAck,
		Flags:          FlagFirstFrag | FlagLastFrag | FlagMultiplex,
		Representation: hdr.Representation,
		FragLen:        sizes.U16(total),
		AuthLen:        hdr.AuthLen,
		CallID:         hdr.CallID,
	}
	h.encodeInto(b)

	binary.LittleEndian.PutUint16(b[16:], bind.MaxTFrag)
	binary.LittleEndian.PutUint16(b[18:], bind.MaxRFrag)
	binary.LittleEndian.PutUint32(b[20:], AssocGroup)
	binary.LittleEndian.PutUint16(b[24:], sizes.U16(secondaryAddrLen))
	copy(b[26:], secondaryAddr) // trailing NUL and pad are already zero

	off := preAddr + secondaryAddrLen + padLen
	b[off] = sizes.U8(len(bind.CtxItems))
	// b[off+1] reserved, b[off+2:off+4] reserved2 — both zero.
	off += 4

	for _, item := range bind.CtxItems {
		result, reason, syntax, ver := ctxResult(item)

		binary.LittleEndian.PutUint16(b[off:], result)
		binary.LittleEndian.PutUint16(b[off+2:], reason)
		copy(b[off+4:], wire.UUIDToLE(syntax))
		binary.LittleEndian.PutUint32(b[off+20:], ver)

		off += CtxItemResultSize
	}

	return b
}

// EncodeBindNak builds a bind_nak, refusing the handshake outright.
func EncodeBindNak(hdr *Header, reason uint16) []byte {
	const nakSize = HeaderSize + 2
	b := make([]byte, nakSize)

	h := Header{
		VerMajor:       5,
		VerMinor:       0,
		Type:           TypeBindNak,
		Flags:          FlagFirstFrag | FlagLastFrag,
		Representation: DataRepresentation,
		FragLen:        nakSize,
		CallID:         hdr.CallID,
	}
	h.encodeInto(b)
	binary.LittleEndian.PutUint16(b[16:], reason)

	return b
}

// EncodeBind builds a bind PDU offering the KMS interface over NDR32. Used by
// the test client; the server only decodes binds.
func EncodeBind(callID uint32) []byte {
	const ctxCount = 1
	total := HeaderSize + 12 + ctxCount*CtxItemSize
	b := make([]byte, total)

	h := Header{
		VerMajor:       5,
		VerMinor:       0,
		Type:           TypeBind,
		Flags:          FlagFirstFrag | FlagLastFrag | FlagMultiplex,
		Representation: DataRepresentation,
		FragLen:        sizes.U16(total),
		CallID:         callID,
	}
	h.encodeInto(b)

	binary.LittleEndian.PutUint16(b[16:], 5840) // max transmit fragment
	binary.LittleEndian.PutUint16(b[18:], 5840) // max receive fragment
	binary.LittleEndian.PutUint32(b[20:], 0)    // assoc group: new association
	b[24] = ctxCount

	off := 28
	binary.LittleEndian.PutUint16(b[off:], 0) // context id
	b[off+2] = 1                              // transfer syntax count
	copy(b[off+4:], wire.UUIDToLE(InterfaceUUID))
	binary.LittleEndian.PutUint32(b[off+20:], 1) // interface version 1.0
	copy(b[off+24:], wire.UUIDToLE(NDR32))
	binary.LittleEndian.PutUint32(b[off+40:], 2) // NDR32 version 2

	return b
}

// AcceptedContext reports whether a bind_ack accepted at least one context.
func AcceptedContext(bindAck []byte) bool {
	if len(bindAck) < HeaderSize+10 {
		return false
	}

	secondaryAddrLen := int(binary.LittleEndian.Uint16(bindAck[24:]))
	const preAddr = 26
	padLen := (4 - ((secondaryAddrLen + preAddr) % 4)) % 4

	off := preAddr + secondaryAddrLen + padLen
	if off >= len(bindAck) {
		return false
	}

	ctxNum := int(bindAck[off])
	off += 4

	for i := 0; i < ctxNum; i++ {
		if off+CtxItemResultSize > len(bindAck) {
			return false
		}
		if binary.LittleEndian.Uint16(bindAck[off:]) == ResultAcceptance {
			return true
		}
		off += CtxItemResultSize
	}
	return false
}
