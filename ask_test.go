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
	"bytes"
	"context"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/goactivate/activate/services/kms"
	"github.com/goactivate/activate/services/productdb"
)

func TestParseAsk(t *testing.T) {
	t.Setenv("KMS_ADDR", "0.0.0.0:1700")
	products := productdb.MustLoad()
	office, ok := products.Application(kms.AppOffice)
	if !ok {
		t.Fatal("the product file has no Office")
	}
	officeSKU := office.Groups[0].Editions[0].SKU.String()
	id := uuid.New()

	for _, tc := range []struct {
		name    string
		args    []string
		addr    string
		problem string
		check   func(t *testing.T, o kms.RequestOptions)
	}{
		{name: "this Activate when no address is given", args: nil, addr: "127.0.0.1:1700"},
		{name: "the address first", args: []string{"kms.lan:1690", "-name", "PC-01"}, addr: "kms.lan:1690",
			check: func(t *testing.T, o kms.RequestOptions) {
				if o.MachineName != "PC-01" {
					t.Errorf("name = %q", o.MachineName)
				}
			}},
		{name: "the address last", args: []string{"-protocol", "4", "kms.lan"}, addr: "kms.lan:1688",
			check: func(t *testing.T, o kms.RequestOptions) {
				if o.Version != 4 {
					t.Errorf("version = %d", o.Version)
				}
			}},
		{name: "an IPv6 address without a port", args: []string{"::1"}, addr: "[::1]:1688"},
		{name: "a product, a machine and a clock", args: []string{"-product", officeSKU, "-id", id.String(), "-clock", "-5h"},
			addr: "127.0.0.1:1700",
			check: func(t *testing.T, o kms.RequestOptions) {
				if o.SkuID.String() != officeSKU || o.ClientMachineID != id || o.ClockOffset != -5*time.Hour {
					t.Errorf("options = %+v", o)
				}
			}},
		{name: "a protocol there is not", args: []string{"-protocol", "7"}, problem: "-protocol is 4, 5 or 6"},
		{name: "a product that is not an ID", args: []string{"-product", "Windows"}, problem: "-product is a SKU ID"},
		{name: "a product Activate does not know", args: []string{"-product", uuid.Nil.String()}, problem: "not a product Activate knows"},
		{name: "a machine ID that is not one", args: []string{"-id", "PC-01"}, problem: "-id is a machine ID"},
		{name: "two addresses", args: []string{"kms.lan", "other.lan"}, problem: "usage"},
		{name: "a flag there is not", args: []string{"-colour", "red"}, problem: "usage"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, err := parseAsk(tc.args, products, io.Discard)
			if tc.problem != "" {
				if err == nil || !strings.Contains(err.Error(), tc.problem) {
					t.Fatalf("err = %v, want one saying %q", err, tc.problem)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if a.addr != tc.addr {
				t.Errorf("addr = %q, want %q", a.addr, tc.addr)
			}
			if tc.check != nil {
				tc.check(t, a.opts)
			}
		})
	}
}

// TestAskSaysWhatTheServerAnswered asks a running Activate as a machine whose
// clock is off, which Activate answers anyway, and reads what ask says of it.
func TestAskSaysWhatTheServerAnswered(t *testing.T) {
	kmsAddr := freeAddr(t)
	t.Setenv("ADDR", "127.0.0.1:0")
	t.Setenv("KMS_ADDR", kmsAddr)
	t.Setenv("DB_NAME", t.TempDir()+"/ask.db")
	t.Chdir(t.TempDir())

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- runContext(ctx) }()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Errorf("runContext returned %v after cancel", err)
		}
	})

	var out, said bytes.Buffer
	code := 1
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline) && code != 0; time.Sleep(50 * time.Millisecond) {
		out.Reset()
		said.Reset()
		code = ask([]string{"-name", "PC-07", "-protocol", "5", "-clock", "-5h"}, &out, &said)
	}
	if code != 0 {
		t.Fatalf("ask = %d: %s", code, said.String())
	}
	for _, want := range []string{
		kmsAddr + " answered Windows 10/11 Pro, v5, in ",
		"  Machine        PC-07, ",
		"  Client count   50, and it needs 25",
		"  Renew every    10080 minutes",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("ask said\n%s\nwithout %q", out.String(), want)
		}
	}
}

func TestAskSaysWhenNothingAnswers(t *testing.T) {
	// A port just given up is one nothing listens on.
	l, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	_ = l.Close()

	var said bytes.Buffer
	if code := ask([]string{addr}, io.Discard, &said); code != 1 {
		t.Fatalf("ask = %d, want 1", code)
	}
	if !strings.Contains(said.String(), addr+" did not answer") {
		t.Errorf("said %q", said.String())
	}
}

// -h asks for the usage, which is an answer rather than a mistake.
func TestAskHelp(t *testing.T) {
	var said bytes.Buffer
	if code := ask([]string{"-h"}, io.Discard, &said); code != 0 {
		t.Errorf("ask -h = %d, want 0", code)
	}
	if !strings.HasPrefix(said.String(), "Usage: activate ask") {
		t.Errorf("ask -h said %q", said.String())
	}
	if code := ask([]string{"-nope"}, io.Discard, io.Discard); code != 2 {
		t.Errorf("ask -nope = %d, want 2", code)
	}
}
