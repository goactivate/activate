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
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/goactivate/activate/services/productdb"
)

func TestWithLCID(t *testing.T) {
	const epid = "03612-00206-563-412907-03-1033-26100.0000-0892025"

	cases := []struct {
		name string
		epid string
		lcid int
		want string
	}{
		{"changes the language only", epid, 2057, "03612-00206-563-412907-03-2057-26100.0000-0892025"},
		{"same language is unchanged", epid, 1033, epid},
		{"not an ePID is left alone", "not-an-epid", 2057, "not-an-epid"},
		{"empty is left alone", "", 2057, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := WithLCID(tc.epid, tc.lcid); got != tc.want {
				t.Errorf("WithLCID(%q, %d) = %q, want %q", tc.epid, tc.lcid, got, tc.want)
			}
		})
	}
}

func TestLCIDOf(t *testing.T) {
	cases := []struct {
		epid string
		want int
	}{
		{"03612-00206-563-412907-03-1033-26100.0000-0892025", 1033},
		{"03612-00096-208-339651-03-1041-26100.0000-0892025", 1041},
		{"03612-00206-563-412907-03-xx-26100.0000-0892025", 0},
		{"", 0},
	}
	for _, tc := range cases {
		if got := LCIDOf(tc.epid); got != tc.want {
			t.Errorf("LCIDOf(%q) = %d, want %d", tc.epid, got, tc.want)
		}
	}
}

// TestNewIdentity checks that a new identity has an ePID for each application,
// in the language asked for, from that application's own key ranges.
func TestNewIdentity(t *testing.T) {
	id := NewIdentity(productdb.MustLoad(), 2057)

	cases := []struct {
		name  string
		epid  string
		group string
	}{
		{"Windows", id.EPIDWindows, "00206"},
		{"Office", id.EPIDOffice, "00206"},
		{"Office 2010", id.EPIDOffice2010, "00096"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if !epidPattern.MatchString(tc.epid) {
				t.Fatalf("ePID %q does not match the expected shape", tc.epid)
			}
			parts := strings.Split(tc.epid, "-")
			if parts[1] != tc.group {
				t.Errorf("group = %s, want %s", parts[1], tc.group)
			}
			if LCIDOf(tc.epid) != 2057 {
				t.Errorf("language = %d, want 2057", LCIDOf(tc.epid))
			}
		})
	}
	if len(id.HWID) != hwidSize {
		t.Errorf("hardware id is %d bytes, want %d", len(id.HWID), hwidSize)
	}
}

// TestSettingsApplyPerRequest checks that the handler reads its settings for
// every request, so a change on the settings page needs no restart.
func TestSettingsApplyPerRequest(t *testing.T) {
	db := productdb.MustLoad()
	settings := DefaultSettings()
	h := NewHandler(db, func() Settings { return settings }, nil, quietLogger())

	ask := func() *ResponseDetail {
		t.Helper()
		req, err := NewRequest(db, RequestOptions{Version: 6})
		if err != nil {
			t.Fatalf("NewRequest: %v", err)
		}
		stub, err := EncodeRequest(req)
		if err != nil {
			t.Fatalf("EncodeRequest: %v", err)
		}
		resp, err := h.Handle(context.Background(), stub, "192.0.2.10")
		if err != nil {
			t.Fatalf("Handle: %v", err)
		}
		detail, err := DecodeResponse(resp, req)
		if err != nil {
			t.Fatalf("DecodeResponse: %v", err)
		}
		return detail
	}

	if got := ask().Response.VLRenewalInterval; got != DefaultRenewalInterval {
		t.Fatalf("renewal interval = %d, want the default %d", got, DefaultRenewalInterval)
	}

	settings.RenewalInterval = 3 * 24 * 60
	settings.ActivationInterval = 60
	settings.ClientCount = 30
	settings.HWID = []byte{1, 2, 3, 4, 5, 6, 7, 8}

	detail := ask()
	if got := detail.Response.VLRenewalInterval; got != 3*24*60 {
		t.Errorf("renewal interval = %d, want 4320", got)
	}
	if got := detail.Response.VLActivationInterval; got != 60 {
		t.Errorf("activation interval = %d, want 60", got)
	}
	if got := detail.Response.CurrentClientCount; got != 30 {
		t.Errorf("client count = %d, want 30", got)
	}
	if !bytes.Equal(detail.HWID, settings.HWID) {
		t.Errorf("hardware id = %x, want %x", detail.HWID, settings.HWID)
	}
}

// TestClockSkew checks that a machine whose clock is out by more than a real
// host allows is still answered, and that the exchange says why it needs a look.
func TestClockSkew(t *testing.T) {
	cases := []struct {
		name  string
		ahead time.Duration // how far the server's clock is ahead of the machine's
		want  string
	}{
		{"in step", 0, ""},
		{"three hours out is allowed", 3 * time.Hour, ""},
		{"five hours behind", 5 * time.Hour, ProblemClock},
		{"five hours ahead", -5 * time.Hour, ProblemClock},
	}

	db := productdb.MustLoad()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := &recordingStore{}
			h := newTestHandler(DefaultSettings(), store)
			h.now = func() time.Time { return time.Now().UTC().Add(tc.ahead) }

			req, err := NewRequest(db, RequestOptions{Version: 5})
			if err != nil {
				t.Fatalf("NewRequest: %v", err)
			}
			stub, err := EncodeRequest(req)
			if err != nil {
				t.Fatalf("EncodeRequest: %v", err)
			}
			if _, err := h.Handle(context.Background(), stub, "192.0.2.10"); err != nil {
				t.Fatalf("Handle: %v", err)
			}
			if got := store.last().Problem; got != tc.want {
				t.Errorf("problem = %q, want %q", got, tc.want)
			}
		})
	}
}

// startServer runs a server on a free loopback port for the length of a test.
func startServer(t *testing.T, store *recordingStore) (*Server, string) {
	t.Helper()

	srv := NewServer("127.0.0.1:0", newTestHandler(DefaultSettings(), store), quietLogger())
	ctx, cancel := context.WithCancel(context.Background())
	srv.Start(ctx)
	t.Cleanup(func() {
		shutdownCtx, done := context.WithTimeout(context.Background(), 5*time.Second)
		defer done()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			t.Errorf("Shutdown: %v", err)
		}
		cancel()
	})

	status := srv.Status()
	if !status.Listening {
		t.Fatalf("not listening: %v", status.Err)
	}
	return srv, status.Addr
}

// TestNotKMSIsRecorded checks that something talking to the KMS port that is not
// a KMS client is written down, and that a connection that sends nothing is not.
func TestNotKMSIsRecorded(t *testing.T) {
	store := &recordingStore{}
	_, addr := startServer(t, store)

	// A connection that sends nothing, as a TCP health check does.
	var d net.Dialer
	quiet, err := d.DialContext(context.Background(), "tcp", addr)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	_ = quiet.Close()

	// A browser pointed at the port.
	browser, err := d.DialContext(context.Background(), "tcp", addr)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	if _, err := browser.Write([]byte("GET / HTTP/1.1\r\nHost: kms\r\n\r\n")); err != nil {
		t.Fatalf("write: %v", err)
	}
	// The server closes the connection once it has written the exchange down.
	// Closing with the rest of the request unread resets the connection rather
	// than ending it, so a reset is as good as an end here; only waiting until
	// the deadline means the server did not close it.
	_ = browser.SetReadDeadline(time.Now().Add(5 * time.Second))
	_, err = io.Copy(io.Discard, browser)
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		t.Fatal("the server did not close a connection that was not KMS")
	}
	_ = browser.Close()

	if store.count() != 1 {
		t.Fatalf("recorded %d exchanges, want 1", store.count())
	}
	e := store.last()
	if e.Problem != ProblemNotKMS || e.RemoteIP != "127.0.0.1" {
		t.Errorf("recorded %+v, want a not-KMS exchange from 127.0.0.1", e)
	}
}

// TestPortTaken checks that a server whose port is in use keeps trying, says
// why it is not answering, and starts answering once the port is free.
func TestPortTaken(t *testing.T) {
	var lc net.ListenConfig
	holder, err := lc.Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	addr := holder.Addr().String()

	srv := NewServer(addr, newTestHandler(DefaultSettings(), nil), quietLogger())
	srv.retry = 20 * time.Millisecond

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	srv.Start(ctx)
	defer func() {
		shutdownCtx, done := context.WithTimeout(context.Background(), 5*time.Second)
		defer done()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			t.Errorf("Shutdown: %v", err)
		}
	}()

	status := srv.Status()
	if status.Listening {
		t.Fatal("listening on a port another program holds")
	}
	_, port, _ := net.SplitHostPort(addr)
	if want := "Another program is using port " + port + "."; status.Problem() != want {
		t.Errorf("Problem() = %q, want %q", status.Problem(), want)
	}

	if err := holder.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	deadline := time.Now().Add(5 * time.Second)
	for !srv.Status().Listening {
		if time.Now().After(deadline) {
			t.Fatalf("still not listening once the port was free: %v", srv.Status().Err)
		}
		time.Sleep(10 * time.Millisecond)
	}
	if got := srv.Status().Port(); strconv.Itoa(got) != port {
		t.Errorf("listening on port %d, want %s", got, port)
	}
}

func TestStatusProblem(t *testing.T) {
	cases := []struct {
		name  string
		err   error
		want  string
		taken bool
	}{
		{"listening", nil, "", false},
		{"in use", &net.OpError{Op: "listen", Err: syscall.EADDRINUSE}, "Another program is using port 1688.", true},
		{"not allowed", fmt.Errorf("listen: %w", syscall.EACCES), "Activate is not allowed to use port 1688.", false},
		{"no such address", syscall.EADDRNOTAVAIL, "This computer has no address 10.9.9.9:1688.", false},
		{"anything else", errors.New("something odd"), "something odd", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			st := Status{Addr: "10.9.9.9:1688", Err: tc.err}
			if got := st.Problem(); got != tc.want {
				t.Errorf("Problem() = %q, want %q", got, tc.want)
			}
			if got := st.PortTaken(); got != tc.taken {
				t.Errorf("PortTaken() = %v, want %v", got, tc.taken)
			}
		})
	}
}

// RetryNow takes a port that has just come free at once, without waiting for
// the next retry, and does nothing to a server that is answering already.
func TestRetryNow(t *testing.T) {
	var lc net.ListenConfig
	holder, err := lc.Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	addr := holder.Addr().String()

	srv := NewServer(addr, newTestHandler(DefaultSettings(), nil), quietLogger())
	srv.retry = time.Hour // never, in a test: only RetryNow can take it

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	srv.Start(ctx)
	defer func() {
		shutdownCtx, done := context.WithTimeout(context.Background(), 5*time.Second)
		defer done()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			t.Errorf("Shutdown: %v", err)
		}
	}()

	waitCtx, stop := context.WithTimeout(ctx, 5*time.Second)
	defer stop()
	if st := srv.RetryNow(waitCtx); st.Listening {
		t.Fatal("took a port another program holds")
	}
	if err := holder.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	// The run loop may not be back in its wait the instant the last try
	// returned, so a try that found nobody waiting is made again.
	deadline := time.Now().Add(5 * time.Second)
	for !srv.RetryNow(waitCtx).Listening {
		if time.Now().After(deadline) {
			t.Fatalf("RetryNow did not take the port once it was free: %v", srv.Status().Err)
		}
		time.Sleep(5 * time.Millisecond)
	}
	if st := srv.RetryNow(waitCtx); !st.Listening {
		t.Fatal("RetryNow upset a server that was answering")
	}
}
