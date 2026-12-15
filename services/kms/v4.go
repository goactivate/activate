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
	"context"
	"encoding/binary"
	"fmt"
	"time"

	"github.com/goactivate/activate/services/kms/internal/sizes"
	"github.com/goactivate/activate/services/kms/kmscrypto"
	"github.com/goactivate/activate/services/kms/wire"
)

// responseMarker is the fixed field sitting between the two body lengths in
// every response. It is written big-endian, so the bytes are 00 00 02 00.
const responseMarker uint32 = 0x00000200

// v4RequestOffset skips bodyLength1 and bodyLength2 to reach the request body.
const v4RequestOffset = 8

// handleV4 answers a Windows Vista/7 or Office 2010 client. v4 sends the
// request in the clear and authenticates it with a trailing 16-byte hash.
func (h *Handler) handleV4(ctx context.Context, stub []byte, c *call) ([]byte, error) {
	if len(stub) < v4RequestOffset+wire.RequestSize {
		return nil, fmt.Errorf("kms: v4 request is %d bytes, need at least %d",
			len(stub), v4RequestOffset+wire.RequestSize)
	}

	req, err := wire.DecodeRequest(stub[v4RequestOffset:])
	if err != nil {
		return nil, fmt.Errorf("kms: decode v4 request: %w", err)
	}

	respBytes := h.buildResponse(req, c).Encode()
	hash := kmscrypto.V4Hash(respBytes)

	bodyLength := len(respBytes) + len(hash)

	out := make([]byte, 0, 12+bodyLength+wire.PadLength(bodyLength))
	out = binary.LittleEndian.AppendUint32(out, sizes.U32(bodyLength))
	out = binary.BigEndian.AppendUint32(out, responseMarker)
	out = binary.LittleEndian.AppendUint32(out, sizes.U32(bodyLength))
	out = append(out, respBytes...)
	out = append(out, hash...)
	out = append(out, wire.Padding(bodyLength)...)

	// Windows Server 2008 R2 mishandles a reply that arrives too fast.
	if h.v4Delay > 0 {
		select {
		case <-time.After(h.v4Delay):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}

	return out, nil
}
