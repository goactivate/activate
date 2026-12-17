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
	"time"

	"github.com/google/uuid"
)

// Problems an exchange can have. An empty Problem is an answered request.
const (
	// ProblemClock is a request answered, from a machine whose clock is more
	// than MaxClockSkew away from the server's. Activate answers it, but a real
	// KMS host would refuse it, and a clock that far out breaks other things on
	// a network: it is worth somebody's attention.
	ProblemClock = "clock"

	// ProblemNotKMS is a connection to the KMS port that was not a KMS request
	// Activate could read: a port scanner, a browser, a stray connection.
	// Nothing was answered.
	ProblemNotKMS = "notkms"
)

// MaxClockSkew is how far a real KMS host lets a client's clock be from its own.
const MaxClockSkew = 4 * time.Hour

// SelfTestMachineID is the machine id the server's self-test asks with. The
// recorder leaves its requests out, so testing the server adds no machine and
// no activity.
var SelfTestMachineID = uuid.MustParse("a17c0a7e-5e1f-4e57-8000-000000001688")

// Exchange is one conversation on the KMS port: what was asked and what was
// answered. It is what the activity page shows.
type Exchange struct {
	// At is when the request arrived, in UTC.
	At       time.Time
	RemoteIP string
	Problem  string

	// What was asked. Empty for ProblemNotKMS.
	Protocol            string // v4, v5 or v6
	MachineName         string
	ClientMachineID     uuid.UUID
	ApplicationID       uuid.UUID
	KMSCountedID        uuid.UUID
	SKUID               uuid.UUID
	LicenseStatus       uint32
	RequiredClientCount uint32
	ClientTime          time.Time

	// What was answered.
	EPID               string
	ClientCount        uint32
	ActivationInterval uint32
	RenewalInterval    uint32
	HWID               []byte // v6 only
	Elapsed            time.Duration
}

// ClockSkew is how far the machine's clock was from the server's: negative
// when the machine is behind.
func (e Exchange) ClockSkew() time.Duration {
	if e.ClientTime.IsZero() {
		return 0
	}
	return e.ClientTime.Sub(e.At)
}

// Recorder keeps exchanges.
//
// The interface lives here, beside the protocol that produces exchanges, so the
// protocol has no opinion about the database behind it. Record must not fail
// the request: a machine is activated whether or not its request could be
// written down, so an implementation logs its own errors.
type Recorder interface {
	Record(ctx context.Context, e Exchange)
}
