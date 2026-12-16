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

package main

import (
	"context"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/goactivate/activate/config"
	"github.com/goactivate/activate/services/kms"
	"github.com/goactivate/activate/services/kms/wire"
	"github.com/goactivate/activate/services/productdb"
	"github.com/goactivate/activate/services/selftest"
)

// askTimeout is how long ask waits for a whole exchange. A KMS server answers
// in milliseconds; one that has not answered in this long is not going to.
const askTimeout = 10 * time.Second

// errAskUsage is a command line ask cannot make sense of, which has been said
// already, with the usage.
var errAskUsage = errors.New("usage")

// asking is what the command line asks for.
type asking struct {
	addr string
	opts kms.RequestOptions
}

// ask asks a KMS server for activation as a machine does, and says what it
// answered: `activate ask kms.lan`. It is how to check a KMS server from
// any machine, Windows or not, without activating anything: nothing on the
// machine it runs on changes. With no address it asks this Activate, at
// KMS_ADDR. The end-to-end tests make their machines' requests with it.
//
// It exits 0 when the server answered in a way a machine accepts, and 1 when
// it did not answer, or answered in a way a machine would not accept. A command
// line it cannot make sense of exits 2, and -h, which asks for the usage, 0, as
// the flag package's own commands do.
func ask(args []string, stdout, stderr io.Writer) int {
	products, err := productdb.Load()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "ask: %v\n", err)
		return 1
	}
	a, err := parseAsk(args, products, stderr)
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	if err != nil {
		if !errors.Is(err, errAskUsage) {
			_, _ = fmt.Fprintf(stderr, "ask: %v\n", err)
		}
		return 2
	}

	ctx, cancel := context.WithTimeout(context.Background(), askTimeout)
	defer cancel()
	started := time.Now()
	res, err := kms.Activate(ctx, a.addr, products, a.opts)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "ask: %s did not answer: %v\n", a.addr, err)
		return 1
	}
	return sayAnswer(stdout, stderr, a, products, res, time.Since(started))
}

// parseAsk reads ask's command line. The address may come before the flags or
// after them, as people write either.
func parseAsk(args []string, products *productdb.DB, stderr io.Writer) (asking, error) {
	fs := flag.NewFlagSet("activate ask", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		_, _ = fmt.Fprint(stderr, "Usage: activate ask [HOST[:PORT]] [flags]\n\n"+
			"Asks a KMS server for activation as a machine does, and says what it answered.\n"+
			"Nothing on this machine changes. With no address it asks this Activate, at KMS_ADDR.\n\n")
		fs.PrintDefaults()
	}
	name := fs.String("name", "", "the machine's name (default this machine's)")
	product := fs.String("product", kms.DefaultSkuID, "the product's SKU ID, as Products lists it")
	id := fs.String("id", "", "the machine's ID, to ask as the same machine again (default a new one)")
	protocol := fs.Uint("protocol", 6, "the version of the protocol: 4, 5 or 6")
	clock := fs.Duration("clock", 0, "how far the machine's clock is from the time, such as -5h")

	var addr string
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		addr, args = args[0], args[1:]
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return asking{}, err
		}
		return asking{}, errAskUsage
	}
	switch {
	case fs.NArg() == 1 && addr == "":
		addr = fs.Arg(0)
	case fs.NArg() > 0:
		fs.Usage()
		return asking{}, errAskUsage
	}
	if addr == "" {
		addr = selftest.Dialable(config.Load().Server.KMSAddr)
	}
	// A machine told a host without a port asks on 1688, and so does this.
	if _, _, err := net.SplitHostPort(addr); err != nil {
		addr = net.JoinHostPort(strings.Trim(addr, "[]"), "1688")
	}

	// It asks as a machine installed with a volume key and not yet activated
	// does, in its grace period.
	a := asking{addr: addr, opts: kms.RequestOptions{
		MachineName:   *name,
		ClockOffset:   *clock,
		LicenseStatus: wire.StatusOOBGrace,
	}}
	if *protocol < 4 || *protocol > 6 {
		return asking{}, fmt.Errorf("-protocol is 4, 5 or 6, not %d", *protocol)
	}
	a.opts.Version = uint16(*protocol)
	sku, err := uuid.Parse(*product)
	if err != nil {
		return asking{}, fmt.Errorf("-product is a SKU ID, such as %s: %w", kms.DefaultSkuID, err)
	}
	if _, ok := products.Edition(sku); !ok {
		return asking{}, fmt.Errorf("-product %s is not a product Activate knows", sku)
	}
	a.opts.SkuID = sku
	if *id != "" {
		if a.opts.ClientMachineID, err = uuid.Parse(*id); err != nil {
			return asking{}, fmt.Errorf("-id is a machine ID, a UUID: %w", err)
		}
	}
	return a, nil
}

// sayAnswer writes what the server answered, and whether a machine would take
// it: an answer whose signature or hash does not check out, or that reports
// fewer clients than the product needs, is one Windows refuses.
func sayAnswer(stdout, stderr io.Writer, a asking, products *productdb.DB, res *kms.ActivationResult, took time.Duration) int {
	resp := res.Detail.Response
	_, _ = fmt.Fprintf(stdout, "%s answered %s, v%d, in %s\n",
		a.addr, products.Name(res.Request.SKUID), res.Request.VersionMajor, took.Round(time.Millisecond))
	row := func(label, value string) { _, _ = fmt.Fprintf(stdout, "  %-14s %s\n", label, value) }
	row("Machine", fmt.Sprintf("%s, %s", res.Request.MachineName, res.Request.ClientMachineID))
	row("Host ePID", resp.KMSEpid)
	row("Client count", fmt.Sprintf("%d, and it needs %d", resp.CurrentClientCount, res.Request.RequiredClientCount))
	row("Renew every", fmt.Sprintf("%d minutes", resp.VLRenewalInterval))
	row("Retry every", fmt.Sprintf("%d minutes", resp.VLActivationInterval))
	if len(res.Detail.HWID) > 0 {
		row("Hardware ID", strings.ToUpper(hex.EncodeToString(res.Detail.HWID)))
	}

	switch {
	case res.Request.VersionMajor == 6 && !res.Detail.HMACVerified:
		_, _ = fmt.Fprintln(stderr, "ask: the answer's signature did not check out, so a machine would refuse it")
		return 1
	case res.Request.VersionMajor == 4 && !res.Detail.HashVerified:
		_, _ = fmt.Fprintln(stderr, "ask: the answer's hash did not check out, so a machine would refuse it")
		return 1
	case resp.CurrentClientCount < res.Request.RequiredClientCount:
		_, _ = fmt.Fprintln(stderr, "ask: it reported fewer clients than the product needs, so a machine would not activate")
		return 1
	}
	return 0
}
