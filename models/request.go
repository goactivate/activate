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

package models

import "time"

// Results of a request, as the activity page names them.
const (
	ResultActivated = "activated" // answered, for a machine that was not yet licensed
	ResultRenewed   = "renewed"   // answered, for a machine that was licensed already
	ResultClock     = "clock"     // answered, though the machine's clock is too far off
	ResultNotKMS    = "notkms"    // not a KMS request; nothing was answered
)

// licensed is the licence status a machine reports when it is activated and
// asking only to renew.
const licensed = 1

// Request is one conversation on the KMS port: what was asked and what was
// answered.
type Request struct {
	ID uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	At time.Time `gorm:"column:at;not null;index:idx_requests_at;index:idx_requests_machine_at,priority:2"`

	// MachineID is empty for a request that was not KMS. Forgetting a machine
	// forgets its requests with it.
	MachineID *uint64  `gorm:"column:machine_id;index:idx_requests_machine_at,priority:1"`
	Machine   *Machine `gorm:"foreignKey:MachineID;constraint:OnDelete:CASCADE"`

	Address string `gorm:"column:address;size:64;not null"`
	Problem string `gorm:"column:problem;size:16;not null"`

	// What was asked.
	Protocol      string     `gorm:"column:protocol;size:4;not null"`
	MachineName   string     `gorm:"column:machine_name;size:255;not null"`
	CMID          string     `gorm:"column:cmid;size:36;not null"`
	AppID         string     `gorm:"column:app_id;size:36;not null"`
	GroupID       string     `gorm:"column:group_id;size:36;not null"`
	SKUID         string     `gorm:"column:sku_id;size:36;not null"`
	LicenseStatus uint32     `gorm:"column:license_status;not null;default:0"`
	ClientsNeeded uint32     `gorm:"column:clients_needed;not null;default:0"`
	ClientTime    *time.Time `gorm:"column:client_time"`

	// What was answered.
	EPID               string `gorm:"column:epid;size:64;not null"`
	ClientCount        uint32 `gorm:"column:client_count;not null;default:0"`
	ActivationInterval uint32 `gorm:"column:activation_interval;not null;default:0"`
	RenewalInterval    uint32 `gorm:"column:renewal_interval;not null;default:0"`
	HWID               string `gorm:"column:hwid;size:16;not null"`
	ElapsedMicros      int64  `gorm:"column:elapsed_us;not null;default:0"`
}

// TableName is declared explicitly so a Go field rename cannot silently rename
// a table.
func (Request) TableName() string { return "requests" }

// Result names what came of the request.
func (r Request) Result() string {
	switch {
	case r.Problem == ResultNotKMS:
		return ResultNotKMS
	case r.Problem == ResultClock:
		return ResultClock
	case r.LicenseStatus == licensed:
		return ResultRenewed
	default:
		return ResultActivated
	}
}

// ClockSkew is how far the machine's clock was from the server's: negative when
// it was behind.
func (r Request) ClockSkew() time.Duration {
	if r.ClientTime == nil {
		return 0
	}
	return r.ClientTime.Sub(r.At)
}

// Elapsed is how long the answer took.
func (r Request) Elapsed() time.Duration { return time.Duration(r.ElapsedMicros) * time.Microsecond }
