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
	"bytes"
	"context"
	"testing"

	"github.com/goactivate/activate/services/kms/rpc"
	"github.com/goactivate/activate/services/productdb"
)

// FuzzHandle feeds the request handler whatever bytes the fuzzer makes, starting
// from real requests of each version. Anything on the network can send anything
// to the KMS port, so the one thing that must hold is that no input panics;
// what it answers is the other tests' business.
//
//	go test ./services/kms -run '^$' -fuzz FuzzHandle -fuzztime 1m
func FuzzHandle(f *testing.F) {
	db := productdb.MustLoad()
	for _, version := range []uint16{4, 5, 6} {
		req, err := NewRequest(db, RequestOptions{Version: version, MachineName: "FUZZ-PC"})
		if err != nil {
			f.Fatalf("NewRequest: %v", err)
		}
		stub, err := EncodeRequest(req)
		if err != nil {
			f.Fatalf("EncodeRequest: %v", err)
		}
		f.Add(stub)
	}
	f.Add([]byte{})
	f.Add(bytes.Repeat([]byte{0xff}, 300))

	h := newTestHandler(DefaultSettings(), nil)
	f.Fuzz(func(t *testing.T, stub []byte) {
		_, _ = h.Handle(context.Background(), stub, "192.0.2.1")
	})
}

// FuzzReadPDU does the same for the RPC framing, which reads before anything
// else does.
func FuzzReadPDU(f *testing.F) {
	f.Add(rpc.EncodeBind(1))
	f.Add([]byte("GET / HTTP/1.1\r\nHost: kms\r\n\r\n"))
	f.Add([]byte{5, 0, 0x0b, 3, 0x10, 0, 0, 0, 0xff, 0xff, 0, 0, 1, 0, 0, 0})

	srv := NewServer("127.0.0.1:0", newTestHandler(DefaultSettings(), nil), quietLogger())
	f.Fuzz(func(t *testing.T, data []byte) {
		pdu, err := readPDU(bytes.NewReader(data))
		if err != nil {
			return
		}
		_, _ = srv.dispatch(context.Background(), pdu, "192.0.2.1")
	})
}
