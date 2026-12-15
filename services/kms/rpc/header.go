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

	"github.com/goactivate/activate/services/kms/internal/sizes"
)

// Header is the 16-byte prefix every connection-oriented PDU carries.
type Header struct {
	VerMajor       byte
	VerMinor       byte
	Type           byte
	Flags          byte
	Representation uint32
	FragLen        uint16
	AuthLen        uint16
	CallID         uint32
}

// DecodeHeader reads the common header. It does not validate FragLen against
// the buffer — the connection loop does that while framing.
func DecodeHeader(b []byte) (*Header, error) {
	if len(b) < HeaderSize {
		return nil, fmt.Errorf("rpc: %d bytes is too short for a PDU header", len(b))
	}

	h := &Header{
		VerMajor:       b[0],
		VerMinor:       b[1],
		Type:           b[2],
		Flags:          b[3],
		Representation: binary.LittleEndian.Uint32(b[4:]),
		FragLen:        binary.LittleEndian.Uint16(b[8:]),
		AuthLen:        binary.LittleEndian.Uint16(b[10:]),
		CallID:         binary.LittleEndian.Uint32(b[12:]),
	}

	if h.VerMajor != 5 {
		return nil, fmt.Errorf("rpc: unsupported protocol version %d.%d", h.VerMajor, h.VerMinor)
	}

	return h, nil
}

func (h *Header) encodeInto(b []byte) {
	b[0] = h.VerMajor
	b[1] = h.VerMinor
	b[2] = h.Type
	b[3] = h.Flags
	binary.LittleEndian.PutUint32(b[4:], h.Representation)
	binary.LittleEndian.PutUint16(b[8:], h.FragLen)
	binary.LittleEndian.PutUint16(b[10:], h.AuthLen)
	binary.LittleEndian.PutUint32(b[12:], h.CallID)
}

// RequestPDU is an opnum-dispatched call. Stub is the KMS request payload.
type RequestPDU struct {
	Header
	AllocHint uint32
	CtxID     uint16
	OpNum     uint16
	Stub      []byte
}

// DecodeRequest parses a request PDU and slices out its stub data.
func DecodeRequest(b []byte) (*RequestPDU, error) {
	h, err := DecodeHeader(b)
	if err != nil {
		return nil, err
	}
	if len(b) < RequestHeaderSize {
		return nil, fmt.Errorf("rpc: %d bytes is too short for a request PDU", len(b))
	}

	r := &RequestPDU{
		Header:    *h,
		AllocHint: binary.LittleEndian.Uint32(b[16:]),
		CtxID:     binary.LittleEndian.Uint16(b[20:]),
		OpNum:     binary.LittleEndian.Uint16(b[22:]),
	}

	stubStart := RequestHeaderSize
	// An object UUID, when present, sits between the header and the stub.
	if r.Flags&FlagObjectUUID != 0 {
		stubStart += 16
	}

	// The stub runs to the end of the fragment, minus any authentication
	// trailer. Trust FragLen over the buffer length so a coalesced read of two
	// PDUs does not bleed into the stub.
	stubEnd := len(b)
	if int(r.FragLen) <= len(b) && int(r.FragLen) >= stubStart {
		stubEnd = int(r.FragLen)
	}
	stubEnd -= int(r.AuthLen)

	if stubStart > stubEnd {
		return nil, fmt.Errorf("rpc: request PDU has no stub data")
	}
	r.Stub = b[stubStart:stubEnd]

	return r, nil
}

// EncodeResponse builds a response PDU carrying stub as its payload.
func EncodeResponse(req *RequestPDU, stub []byte) []byte {
	total := ResponseHeaderSize + len(stub)
	b := make([]byte, total)

	h := Header{
		VerMajor:       req.VerMajor,
		VerMinor:       req.VerMinor,
		Type:           TypeResponse,
		Flags:          FlagFirstFrag | FlagLastFrag,
		Representation: req.Representation,
		FragLen:        sizes.U16(total),
		AuthLen:        0,
		CallID:         req.CallID,
	}
	h.encodeInto(b)

	binary.LittleEndian.PutUint32(b[16:], sizes.U32(len(stub)))
	binary.LittleEndian.PutUint16(b[20:], req.CtxID)
	b[22] = 0 // cancel count
	b[23] = 0 // padding
	copy(b[24:], stub)

	return b
}

// EncodeFault builds a fault PDU. Sent when a request arrives that cannot be
// answered, so the client fails fast instead of waiting out its timeout.
func EncodeFault(req *Header, status uint32) []byte {
	const faultSize = 32
	b := make([]byte, faultSize)

	h := Header{
		VerMajor:       5,
		VerMinor:       0,
		Type:           TypeFault,
		Flags:          FlagFirstFrag | FlagLastFrag,
		Representation: DataRepresentation,
		FragLen:        faultSize,
		CallID:         req.CallID,
	}
	h.encodeInto(b)

	binary.LittleEndian.PutUint32(b[16:], 0) // alloc hint
	binary.LittleEndian.PutUint16(b[20:], 0) // context id
	b[22] = 0                                // cancel count
	b[23] = 0                                // reserved
	binary.LittleEndian.PutUint32(b[24:], status)
	binary.LittleEndian.PutUint32(b[28:], 0) // reserved

	return b
}

// EncodeRequestPDU builds a request PDU carrying stub. Used by the test client.
func EncodeRequestPDU(callID uint32, ctxID, opNum uint16, stub []byte) []byte {
	total := RequestHeaderSize + len(stub)
	b := make([]byte, total)

	h := Header{
		VerMajor:       5,
		VerMinor:       0,
		Type:           TypeRequest,
		Flags:          FlagFirstFrag | FlagLastFrag,
		Representation: DataRepresentation,
		FragLen:        sizes.U16(total),
		CallID:         callID,
	}
	h.encodeInto(b)

	binary.LittleEndian.PutUint32(b[16:], sizes.U32(len(stub)))
	binary.LittleEndian.PutUint16(b[20:], ctxID)
	binary.LittleEndian.PutUint16(b[22:], opNum)
	copy(b[24:], stub)

	return b
}

// ResponseStub extracts the stub payload from a response PDU.
func ResponseStub(pdu []byte) ([]byte, error) {
	h, err := DecodeHeader(pdu)
	if err != nil {
		return nil, err
	}
	if h.Type == TypeFault {
		return nil, fmt.Errorf("rpc: server returned a fault PDU")
	}
	if h.Type != TypeResponse {
		return nil, fmt.Errorf("rpc: expected a response PDU, got type %d", h.Type)
	}
	if len(pdu) < ResponseHeaderSize {
		return nil, fmt.Errorf("rpc: response PDU is %d bytes, too short", len(pdu))
	}

	end := len(pdu)
	if int(h.FragLen) <= len(pdu) && int(h.FragLen) >= ResponseHeaderSize {
		end = int(h.FragLen)
	}
	return pdu[ResponseHeaderSize:end], nil
}
