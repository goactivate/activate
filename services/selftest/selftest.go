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

// Package selftest asks Activate's own KMS port to activate a made-up machine,
// once in each version of the protocol, and checks every answer.
//
// The exchange goes over TCP to the port machines use, through the same code a
// machine's request takes, so a test that passes says the server answers. It
// does not say machines can reach it: the test comes from inside the server,
// and a firewall between a machine and Activate is not in its way.
package selftest

import (
	"context"
	"encoding/hex"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/goactivate/activate/apierr"
	"github.com/goactivate/activate/services/kms"
	"github.com/goactivate/activate/services/productdb"
)

// MachineName is the name the test asks with. The recorder knows the test by
// its machine id (kms.SelfTestMachineID) rather than this, so a machine that
// happens to have the same name is still recorded.
const MachineName = "ACTIVATE-SELF-TEST"

// A case is one exchange: a version of the protocol, and a product of the kind
// that speaks it.
type testCase struct {
	version uint16
	sku     uuid.UUID
}

// cases are newest first, as the overview lists them. Each version is asked
// for a product that really speaks it: Windows 10 and 11 speak v6, Office 2013
// v5, and Windows 7 v4.
var cases = []testCase{
	{6, uuid.MustParse("2de67392-b7a7-462a-b1ca-108dd189f588")}, // Windows 10/11 Pro
	{5, uuid.MustParse("b322da9c-a2e2-4058-9e4e-f59a6970bd69")}, // Office Professional Plus 2013
	{4, uuid.MustParse("ae2ee509-1b34-41c0-acb7-6d4650168915")}, // Windows 7 Enterprise
}

// eachTimeout bounds one exchange. A v4 answer is held back a second on
// purpose (see kms.Handler), so this leaves room for that and a slow machine.
const eachTimeout = 10 * time.Second

// Result is one exchange of the test.
type Result struct {
	// Protocol is the version asked in: v6, v5 or v4.
	Protocol string
	// Product is what the made-up machine asked to activate.
	Product string
	// Passed is true when the answer came, read correctly, and proved itself
	// as its version can.
	Passed bool
	// Checked says, in words, what was checked of the answer.
	Checked string
	// Problem says, in words, why the exchange did not pass.
	Problem string
	// Count is the client count the server reported.
	Count uint32
	// EPID is the ePID the server gave.
	EPID string
	// HWID is the hardware id, which only v6 answers carry.
	HWID string
	// Elapsed is how long the exchange took, connecting included.
	Elapsed time.Duration
}

// Tester runs the test against one server.
type Tester struct {
	products *productdb.DB
	status   func() kms.Status
}

// New returns a tester for the server whose state status reports: where it
// listens, and whether it is listening at all.
func New(products *productdb.DB, status func() kms.Status) *Tester {
	return &Tester{products: products, status: status}
}

// Run makes the three exchanges, one after another, and returns their results
// in the order of cases. A server that is not listening is refused outright:
// there is nothing to test, and the overview already says why.
func (t *Tester) Run(ctx context.Context) ([]Result, error) {
	st := t.status()
	if !st.Listening {
		return nil, apierr.Unavailable("Activate is not answering machines, so there is nothing to test: %s", st.Problem())
	}
	addr := Dialable(st.Addr)

	out := make([]Result, 0, len(cases))
	for _, c := range cases {
		out = append(out, t.one(ctx, addr, c))
	}
	return out, nil
}

func (t *Tester) one(ctx context.Context, addr string, c testCase) Result {
	r := Result{Protocol: fmt.Sprintf("v%d", c.version), Product: t.products.Name(c.sku)}

	ctx, cancel := context.WithTimeout(ctx, eachTimeout)
	defer cancel()
	started := time.Now()
	res, err := kms.Activate(ctx, addr, t.products, kms.RequestOptions{
		Version:         c.version,
		SkuID:           c.sku,
		ClientMachineID: kms.SelfTestMachineID,
		MachineName:     MachineName,
	})
	r.Elapsed = time.Since(started)
	if err != nil {
		r.Problem = "No answer: " + err.Error()
		return r
	}

	resp := res.Detail.Response
	r.Count = resp.CurrentClientCount
	r.EPID = resp.KMSEpid
	if len(res.Detail.HWID) > 0 {
		r.HWID = strings.ToUpper(hex.EncodeToString(res.Detail.HWID))
	}

	switch {
	case c.version == 6 && !res.Detail.HMACVerified:
		r.Problem = "The answer's signature did not check out."
	case c.version == 4 && !res.Detail.HashVerified:
		r.Problem = "The answer's hash did not check out."
	case resp.CurrentClientCount < res.Request.RequiredClientCount:
		r.Problem = fmt.Sprintf("It reported %d clients, fewer than the %d the product needs.", resp.CurrentClientCount, res.Request.RequiredClientCount)
	default:
		r.Passed = true
		r.Checked = map[uint16]string{
			6: "Signature checked",
			5: "Decrypted with the v5 key",
			4: "Hash checked",
		}[c.version]
	}
	return r
}

// Dialable is the address to reach a listener on from the same machine. A
// listener on every interface (":1688", "0.0.0.0:1688", "[::]:1688") is not
// an address to dial, so its loopback is used: the port is the same, and the
// way in is the shortest there is.
func Dialable(listen string) string {
	host, port, err := net.SplitHostPort(listen)
	if err != nil {
		return listen
	}
	switch host {
	case "", "0.0.0.0":
		host = "127.0.0.1"
	case "::":
		host = "::1"
	}
	return net.JoinHostPort(host, port)
}
