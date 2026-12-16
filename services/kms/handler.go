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
	"log/slog"
	"time"

	"github.com/goactivate/activate/services/kms/internal/sizes"
	"github.com/goactivate/activate/services/kms/wire"
	"github.com/goactivate/activate/services/productdb"
)

// genericHeaderSize covers bodyLength1, bodyLength2, versionMinor and
// versionMajor: enough to decide which protocol version a request is.
const genericHeaderSize = 12

// v4Delay slows v4 replies. Windows Server 2008 R2 mishandles a reply that
// arrives too quickly, so every v4 answer waits a second.
const v4Delay = time.Second

// Handler turns a decoded RPC stub into a KMS response. It holds no state of its
// own between requests and is safe for concurrent use.
type Handler struct {
	db       *productdb.DB
	settings SettingsSource
	recorder Recorder
	log      *slog.Logger

	// v4Delay and now are fields so the tests can run without waiting a second
	// for every v4 exchange, and can put a client's clock where they need it.
	v4Delay time.Duration
	now     func() time.Time
}

// NewHandler builds a handler. recorder may be nil, to keep nothing.
func NewHandler(db *productdb.DB, settings SettingsSource, recorder Recorder, log *slog.Logger) *Handler {
	if log == nil {
		log = slog.Default()
	}
	if settings == nil {
		defaults := DefaultSettings()
		settings = func() Settings { return defaults }
	}
	return &Handler{
		db:       db,
		settings: settings,
		recorder: recorder,
		log:      log,
		v4Delay:  v4Delay,
		now:      func() time.Time { return time.Now().UTC() },
	}
}

// call carries one request through the version handlers: the settings it is
// answered with, read once so that a change made halfway through cannot answer
// a request with two different identities, and the exchange being written down.
type call struct {
	settings Settings
	exchange Exchange
}

// Handle dispatches a request stub to its protocol version and returns the
// response stub. Every request is recorded, answered or not.
func (h *Handler) Handle(ctx context.Context, stub []byte, remoteIP string) ([]byte, error) {
	started := h.now()
	c := &call{
		settings: h.settings().withDefaults(),
		exchange: Exchange{At: started, RemoteIP: remoteIP},
	}

	out, err := h.dispatch(ctx, stub, c)
	if err != nil {
		h.recordNotKMS(ctx, started, remoteIP)
		return nil, err
	}

	c.exchange.Elapsed = h.now().Sub(started)
	h.record(ctx, c.exchange)
	return out, nil
}

func (h *Handler) dispatch(ctx context.Context, stub []byte, c *call) ([]byte, error) {
	if len(stub) < genericHeaderSize {
		return nil, fmt.Errorf("kms: request stub is %d bytes, too short to identify a version", len(stub))
	}

	versionMajor := binary.LittleEndian.Uint16(stub[10:])
	versionMinor := binary.LittleEndian.Uint16(stub[8:])

	h.log.Debug("KMS request received",
		"version", fmt.Sprintf("%d.%d", versionMajor, versionMinor),
		"bytes", len(stub),
		"remote", c.exchange.RemoteIP,
	)

	switch versionMajor {
	case 4:
		return h.handleV4(ctx, stub, c)
	case 5:
		return h.handleV5(ctx, stub, c)
	case 6:
		return h.handleV6(ctx, stub, c)
	default:
		return nil, fmt.Errorf("kms: unsupported protocol version %d.%d", versionMajor, versionMinor)
	}
}

// buildResponse applies the logic every version shares: pick the ePID, decide
// the reported client count, and write down what was asked and answered.
func (h *Handler) buildResponse(req *wire.Request, c *call) *wire.Response {
	s := c.settings

	epid := s.epidFor(req.ApplicationID)
	if epid == "" {
		epid = GenerateEPID(h.db.HostKey(req.ApplicationID), DefaultLCID)
	}
	count := h.clientCount(req.RequiredClientCount, s.ClientCount)

	e := &c.exchange
	e.Protocol = fmt.Sprintf("v%d", req.VersionMajor)
	e.MachineName = req.MachineName
	e.ClientMachineID = req.ClientMachineID
	e.ApplicationID = req.ApplicationID
	e.KMSCountedID = req.KMSCountedID
	e.SKUID = req.SKUID
	e.LicenseStatus = uint32(req.LicenseStatus)
	e.RequiredClientCount = req.RequiredClientCount
	e.ClientTime = req.RequestTimeUTC()
	e.EPID = epid
	e.ClientCount = count
	e.ActivationInterval = sizes.U32(s.ActivationInterval)
	e.RenewalInterval = sizes.U32(s.RenewalInterval)

	// Answered all the same: the machine activates, and the activity page says
	// its clock needs setting right.
	if skew := e.ClockSkew(); skew > MaxClockSkew || skew < -MaxClockSkew {
		e.Problem = ProblemClock
	}

	h.log.Info("activation request",
		"machine", req.MachineName,
		"cmid", req.ClientMachineID.String(),
		"sku", h.db.Name(req.SKUID),
		"status", req.LicenseStatus.String(),
		"remote", e.RemoteIP,
		"problem", e.Problem,
	)

	return &wire.Response{
		VersionMinor:         req.VersionMinor,
		VersionMajor:         req.VersionMajor,
		KMSEpid:              epid,
		ClientMachineID:      req.ClientMachineID,
		ResponseTime:         req.RequestTime,
		CurrentClientCount:   count,
		VLActivationInterval: sizes.U32(s.ActivationInterval),
		VLRenewalInterval:    sizes.U32(s.RenewalInterval),
	}
}

// ClientCount is how many active clients are claimed to a client that needs
// required, when Settings › Server sets configured: zero for always enough.
//
// Windows only activates when the reported count meets the product's threshold,
// and treats a count in the lower band as suspicious. Reporting twice the
// requested minimum is what a healthy real KMS host looks like, so that is the
// default, and a configured count is kept inside the band a client accepts.
// It is exported for the products page, which says what each product is told.
func ClientCount(required uint32, configured int) uint32 {
	minClients := required
	recommended := minClients * 2

	if configured <= 0 {
		return recommended
	}
	n := sizes.U32(configured)

	switch {
	case n < minClients:
		return minClients + 1
	case n > recommended:
		return recommended
	default:
		return n
	}
}

// ClientCountFor is ClientCount for a product that needs needed clients, as
// the catalog counts them.
func ClientCountFor(needed, configured int) uint32 {
	return ClientCount(sizes.U32(needed), configured)
}

// clientCount is ClientCount, saying so in the log when the count set is too
// low for the product asked for and is raised.
func (h *Handler) clientCount(required uint32, configured int) uint32 {
	if configured > 0 && sizes.U32(configured) < required {
		h.log.Warn("the client count set is below what this product needs; reporting one more than it needs",
			"configured", configured, "needed", required)
	}
	return ClientCount(required, configured)
}

func (h *Handler) record(ctx context.Context, e Exchange) {
	if h.recorder != nil {
		h.recorder.Record(ctx, e)
	}
}

// recordNotKMS writes down a connection that was not a KMS request Activate
// could read.
func (h *Handler) recordNotKMS(ctx context.Context, at time.Time, remoteIP string) {
	h.record(ctx, Exchange{At: at, RemoteIP: remoteIP, Problem: ProblemNotKMS})
}
