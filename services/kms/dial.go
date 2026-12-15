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
	"fmt"
	"net"
	"time"

	"github.com/goactivate/activate/services/kms/rpc"
	"github.com/goactivate/activate/services/kms/wire"
	"github.com/goactivate/activate/services/productdb"
)

// ActivationResult is what a full client exchange produced.
type ActivationResult struct {
	Request  *wire.Request
	Detail   *ResponseDetail
	Elapsed  time.Duration
	BoundOK  bool
	ServerIP string
}

// Activate performs a complete activation exchange against a KMS server: bind,
// then one request. It is the client half used by the server's self-test and the
// end-to-end tests.
func Activate(ctx context.Context, addr string, db *productdb.DB, opts RequestOptions) (*ActivationResult, error) {
	started := time.Now()

	var d net.Dialer
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("kms: dial %s: %w", addr, err)
	}
	defer func() { _ = conn.Close() }()

	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	} else {
		_ = conn.SetDeadline(time.Now().Add(30 * time.Second))
	}

	result := &ActivationResult{ServerIP: conn.RemoteAddr().String()}

	// Bind.
	const callID uint32 = 1
	if _, err := conn.Write(rpc.EncodeBind(callID)); err != nil {
		return nil, fmt.Errorf("kms: send bind: %w", err)
	}
	bindAck, err := readPDU(conn)
	if err != nil {
		return nil, fmt.Errorf("kms: read bind_ack: %w", err)
	}
	hdr, err := rpc.DecodeHeader(bindAck)
	if err != nil {
		return nil, fmt.Errorf("kms: decode bind_ack: %w", err)
	}
	if hdr.Type != rpc.TypeBindAck {
		return nil, fmt.Errorf("kms: server refused the bind (PDU type %d)", hdr.Type)
	}
	result.BoundOK = rpc.AcceptedContext(bindAck)
	if !result.BoundOK {
		return nil, fmt.Errorf("kms: server accepted no presentation context")
	}

	// Activation request.
	req, err := NewRequest(db, opts)
	if err != nil {
		return nil, err
	}
	result.Request = req

	stub, err := EncodeRequest(req)
	if err != nil {
		return nil, err
	}
	if _, err := conn.Write(rpc.EncodeRequestPDU(callID+1, 0, 0, stub)); err != nil {
		return nil, fmt.Errorf("kms: send request: %w", err)
	}

	respPDU, err := readPDU(conn)
	if err != nil {
		return nil, fmt.Errorf("kms: read response: %w", err)
	}
	respStub, err := rpc.ResponseStub(respPDU)
	if err != nil {
		return nil, err
	}

	detail, err := DecodeResponse(respStub, req)
	if err != nil {
		return nil, err
	}
	result.Detail = detail
	result.Elapsed = time.Since(started)

	return result, nil
}
