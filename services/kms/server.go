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

// Package kms is a KMS (Key Management Service) activation server.
//
// The protocol is DCE/RPC over raw TCP on port 1688, not HTTP: a client binds,
// issues a single opnum-0 call carrying an encrypted activation request, and
// reads back a response proving the server holds the protocol key. Three
// protocol versions are spoken — v4, v5 and v6 — differing in how the payload
// is encrypted and authenticated.
package kms

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"strconv"
	"sync"
	"syscall"
	"time"

	"github.com/goactivate/activate/services/kms/rpc"
)

const (
	// maxPDUSize bounds a single fragment. Clients negotiate around 4280 bytes;
	// this leaves headroom while refusing an absurd frag_len.
	maxPDUSize = 16 * 1024

	// idleTimeout closes a connection that goes quiet. Windows clients issue
	// one bind plus one request and then disconnect.
	idleTimeout = 60 * time.Second

	// writeTimeout bounds a slow or stalled client read.
	writeTimeout = 30 * time.Second

	// BindRetry is how long the server waits to try the KMS port again when it
	// could not have it.
	BindRetry = 30 * time.Second
)

// rpcFaultUnspecified is the generic fault status returned when a request
// cannot be answered.
const rpcFaultUnspecified uint32 = 0x1C010001 // nca_s_fault_ndr

// Status says whether the KMS port is being answered.
type Status struct {
	Listening bool

	// Addr is the address listened on, or the one asked for when the server is
	// not listening.
	Addr string

	// Since is when the server started listening, or first failed to.
	Since time.Time

	// Err is why the server is not listening.
	Err error
}

// Port is the port the status is about, or zero when the address has none.
func (st Status) Port() int {
	_, port, err := net.SplitHostPort(st.Addr)
	if err != nil {
		return 0
	}
	n, _ := strconv.Atoi(port)
	return n
}

// PortTaken reports whether the port is not being answered because another
// program has it: most often the KMS server Activate is replacing, still
// running, which the overview says so that it can be stopped.
func (st Status) PortTaken() bool {
	return errors.Is(st.Err, syscall.EADDRINUSE)
}

// Problem says, in words, why the port is not being answered.
func (st Status) Problem() string {
	switch {
	case st.Err == nil:
		return ""
	case errors.Is(st.Err, syscall.EADDRINUSE):
		return fmt.Sprintf("Another program is using port %d.", st.Port())
	case errors.Is(st.Err, syscall.EACCES):
		return fmt.Sprintf("Activate is not allowed to use port %d.", st.Port())
	case errors.Is(st.Err, syscall.EADDRNOTAVAIL):
		return fmt.Sprintf("This computer has no address %s.", st.Addr)
	default:
		return st.Err.Error()
	}
}

// Server accepts KMS activation connections.
type Server struct {
	addr    string
	handler *Handler
	log     *slog.Logger
	retry   time.Duration

	mu       sync.Mutex
	listener net.Listener
	status   Status
	closed   bool
	stop     chan struct{}
	// wake is how RetryNow cuts the wait between tries short. It carries
	// the channel the try is reported done on.
	wake chan chan struct{}

	wg sync.WaitGroup
}

// NewServer builds a KMS server that listens on addr and answers with handler.
func NewServer(addr string, handler *Handler, log *slog.Logger) *Server {
	if log == nil {
		log = slog.Default()
	}
	return &Server{
		addr:    addr,
		handler: handler,
		log:     log,
		retry:   BindRetry,
		status:  Status{Addr: addr},
		stop:    make(chan struct{}),
		wake:    make(chan chan struct{}),
	}
}

// Handler exposes the request handler, mainly so tests can drive the protocol
// without opening a socket.
func (s *Server) Handler() *Handler { return s.handler }

// Status says whether the port is being answered.
func (s *Server) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.status
}

// Start takes the port and serves it in the background.
//
// A port that is taken is not a reason to stop. The web interface still has
// everything to show and somewhere to say what is wrong, and the program that
// has the port is very often the KMS server Activate is replacing, not yet
// stopped, so the server keeps trying, every BindRetry, until the port is free.
// The first try is made before Start returns, so Status is meaningful at once.
func (s *Server) Start(ctx context.Context) {
	listener := s.bind(ctx)

	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		s.run(ctx, listener)
	}()
}

// run serves the listener it is given, and whenever it has none, waits and
// tries to take the port again.
func (s *Server) run(ctx context.Context, listener net.Listener) {
	for {
		if listener == nil {
			var tried chan struct{}
			select {
			case <-ctx.Done():
				return
			case <-s.stop:
				return
			case <-time.After(s.retry):
			case tried = <-s.wake:
			}
			listener = s.bind(ctx)
			if tried != nil {
				close(tried)
			}
			continue
		}

		s.acceptLoop(ctx, listener)
		listener = nil

		if s.isClosed() || ctx.Err() != nil {
			return
		}
		// The listener failed under the server, which is rare and is not a
		// reason to stop answering: say so, and take the port again.
		s.setDown(errors.New("the listener stopped"))
	}
}

// RetryNow tries to take the port at once, rather than at the next retry, and
// returns the status after the try: the overview's "Try again now", for when
// the program that had the port has just been stopped. A server that is
// answering already, or has been shut down, is not waiting to try, and its
// status is returned as it is.
func (s *Server) RetryNow(ctx context.Context) Status {
	tried := make(chan struct{})
	select {
	case s.wake <- tried:
		select {
		case <-tried:
		case <-ctx.Done():
		}
	default:
	}
	return s.Status()
}

// bind tries to take the port, recording the outcome in the status.
func (s *Server) bind(ctx context.Context) net.Listener {
	var lc net.ListenConfig
	listener, err := lc.Listen(ctx, "tcp", s.addr)
	if err != nil {
		s.setDown(err)
		return nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		_ = listener.Close()
		return nil
	}
	s.listener = listener
	s.status = Status{Listening: true, Addr: listener.Addr().String(), Since: time.Now().UTC()}
	s.log.Info("KMS server listening", "addr", listener.Addr().String())
	return listener
}

// setDown records that the port is not being answered. It warns once for each
// new reason and keeps the repeats at debug, so a port held by another program
// for an afternoon does not fill the log.
func (s *Server) setDown(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	repeat := !s.status.Listening && s.status.Err != nil && s.status.Err.Error() == err.Error()
	if repeat {
		s.log.Debug("KMS port still unavailable", "addr", s.addr, "error", err)
		return
	}
	s.listener = nil
	s.status = Status{Addr: s.addr, Since: time.Now().UTC(), Err: err}
	s.log.Warn("cannot listen on the KMS port; trying again",
		"addr", s.addr, "every", s.retry.String(), "error", err)
}

func (s *Server) isClosed() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.closed
}

func (s *Server) acceptLoop(ctx context.Context, listener net.Listener) {
	// backoff spaces out retries after an accept error that is not the end of
	// the listener, such as running out of file descriptors, so that it does
	// not become a loop that spins and logs as fast as it can.
	var backoff time.Duration
	for {
		conn, err := listener.Accept()
		if err != nil {
			if s.isClosed() || errors.Is(err, net.ErrClosed) || ctx.Err() != nil {
				return
			}
			backoff = min(max(2*backoff, 5*time.Millisecond), time.Second)
			s.log.Error("KMS accept failed", "error", err, "retry_in", backoff.String())
			select {
			case <-time.After(backoff):
			case <-ctx.Done():
				return
			}
			continue
		}
		backoff = 0

		s.wg.Add(1)
		go func() {
			defer s.wg.Done()
			s.handleConn(ctx, conn)
		}()
	}
}

// Shutdown stops accepting and waits for in-flight connections, bounded by ctx.
func (s *Server) Shutdown(ctx context.Context) error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	s.closed = true
	close(s.stop)
	listener := s.listener
	s.mu.Unlock()

	if listener != nil {
		if err := listener.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
			s.log.Warn("KMS listener close failed", "error", err)
		}
	}

	done := make(chan struct{})
	go func() {
		s.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		s.log.Info("KMS server stopped")
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *Server) handleConn(ctx context.Context, conn net.Conn) {
	defer func() { _ = conn.Close() }()

	// Whatever a connection sends, it must not take the server down with it:
	// the parsers check every length, and this is for the case they missed.
	defer func() {
		if r := recover(); r != nil {
			s.log.Error("KMS connection failed unexpectedly", "remote", conn.RemoteAddr().String(), "panic", fmt.Sprint(r))
		}
	}()

	remote := conn.RemoteAddr().String()
	remoteIP := remote
	if host, _, err := net.SplitHostPort(remote); err == nil {
		remoteIP = host
	}

	s.log.Debug("KMS connection opened", "remote", remote)
	defer s.log.Debug("KMS connection closed", "remote", remote)

	// Closing the socket unblocks a connection parked in Read when the server
	// shuts down mid-request.
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()

	for {
		if err := conn.SetReadDeadline(time.Now().Add(idleTimeout)); err != nil {
			return
		}

		pdu, err := readPDU(conn)
		if err != nil {
			if notKMS(err) && ctx.Err() == nil {
				s.log.Debug("not a KMS request", "remote", remote, "error", err)
				s.handler.recordNotKMS(ctx, time.Now().UTC(), remoteIP)
			}
			return
		}

		reply, keepAlive := s.dispatch(ctx, pdu, remoteIP)
		if reply != nil {
			if err := conn.SetWriteDeadline(time.Now().Add(writeTimeout)); err != nil {
				return
			}
			if _, err := conn.Write(reply); err != nil {
				s.log.Debug("KMS write failed", "remote", remote, "error", err)
				return
			}
		}
		if !keepAlive {
			return
		}
	}
}

// notKMS reports whether a read failed because what arrived was not KMS, as
// opposed to the connection simply ending.
//
// A connection that closes without sending anything is not recorded: that is
// a TCP health check or a port scan's first pass, and it would bury the
// activity page in rows that say nothing. One that sends bytes that are not a
// KMS request is recorded, because that is something on the network talking to
// this port that should not be.
func notKMS(err error) bool {
	if errors.Is(err, io.EOF) || errors.Is(err, net.ErrClosed) {
		return false
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return false
	}
	var opErr *net.OpError
	if errors.As(err, &opErr) {
		// Reset by the peer, and the like: the connection ending, not content.
		return false
	}
	return true
}

// dispatch routes one PDU and reports whether the connection should stay open.
func (s *Server) dispatch(ctx context.Context, pdu []byte, remoteIP string) (reply []byte, keepAlive bool) {
	hdr, err := rpc.DecodeHeader(pdu)
	if err != nil {
		s.log.Debug("malformed RPC header", "remote", remoteIP, "error", err)
		s.handler.recordNotKMS(ctx, time.Now().UTC(), remoteIP)
		return nil, false
	}

	switch hdr.Type {
	case rpc.TypeBind:
		bind, err := rpc.DecodeBind(pdu)
		if err != nil {
			s.log.Debug("malformed RPC bind", "remote", remoteIP, "error", err)
			s.handler.recordNotKMS(ctx, time.Now().UTC(), remoteIP)
			return rpc.EncodeBindNak(hdr, 0), false
		}
		s.log.Debug("RPC bind", "remote", remoteIP, "contexts", len(bind.CtxItems))
		return rpc.EncodeBindAck(hdr, bind, s.Status().Port()), true

	case rpc.TypeRequest:
		req, err := rpc.DecodeRequest(pdu)
		if err != nil {
			s.log.Debug("malformed RPC request", "remote", remoteIP, "error", err)
			s.handler.recordNotKMS(ctx, time.Now().UTC(), remoteIP)
			return rpc.EncodeFault(hdr, rpcFaultUnspecified), false
		}

		// Handle records a request it cannot answer itself.
		stub, err := s.handler.Handle(ctx, req.Stub, remoteIP)
		if err != nil {
			s.log.Info("could not answer a KMS request", "remote", remoteIP, "error", err)
			return rpc.EncodeFault(hdr, rpcFaultUnspecified), false
		}
		return rpc.EncodeResponse(req, stub), true

	default:
		s.log.Debug("unexpected RPC PDU type", "remote", remoteIP, "type", hdr.Type)
		s.handler.recordNotKMS(ctx, time.Now().UTC(), remoteIP)
		return nil, false
	}
}

// readPDU reads exactly one PDU, using the header's frag_len to frame it. This
// is why the server does not simply read a fixed-size buffer: TCP is free to
// split or coalesce these.
func readPDU(r io.Reader) ([]byte, error) {
	header := make([]byte, rpc.HeaderSize)
	if _, err := io.ReadFull(r, header); err != nil {
		return nil, err
	}

	hdr, err := rpc.DecodeHeader(header)
	if err != nil {
		return nil, err
	}

	fragLen := int(hdr.FragLen)
	if fragLen < rpc.HeaderSize || fragLen > maxPDUSize {
		return nil, fmt.Errorf("kms: PDU fragment length %d is out of range", fragLen)
	}

	pdu := make([]byte, fragLen)
	copy(pdu, header)

	if fragLen > rpc.HeaderSize {
		if _, err := io.ReadFull(r, pdu[rpc.HeaderSize:]); err != nil {
			return nil, err
		}
	}

	return pdu, nil
}
