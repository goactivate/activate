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

// Package models holds the GORM structs and pure per-row methods.
//
// No queries live here. A model that knows how to load itself is a model that
// every package can query from, and the rule that services own their tables
// stops meaning anything.
//
// Every column carries an explicit gorm column tag and every model declares
// TableName, so a Go field rename cannot silently rename a column or a table.
package models

import "time"

// How long a KMS activation lasts without a word from the machine, and how long
// a machine may go quiet before it is worth a look.
const (
	ActivationLasts = 180 * 24 * time.Hour
	QuietAfter      = 14 * 24 * time.Hour
)

// The states a machine can be in, by when it last asked.
const (
	StateActive = "active" // asked in the last 14 days
	StateQuiet  = "quiet"  // not for over 14 days, but still activated
	StateLapsed = "lapsed" // not for 180 days, so its activation has run out
)

// Machine is a computer that has asked Activate to activate something.
//
// A machine is known by its name, not by the client machine id Windows gives it.
// The id changes when a computer is re-imaged, which is still the same computer
// to whoever looks after it, and a clone made without sysprep keeps its
// original's id under a new name, which is not. The name is matched without
// regard to case, through NameKey.
type Machine struct {
	ID      uint64 `gorm:"column:id;primaryKey;autoIncrement"`
	NameKey string `gorm:"column:name_key;size:255;not null;uniqueIndex:uidx_machines_name_key"`
	Name    string `gorm:"column:name;size:255;not null"`

	// CMID is the client machine id of its latest request.
	CMID    string `gorm:"column:cmid;size:36;not null;index:idx_machines_cmid"`
	Address string `gorm:"column:address;size:64;not null"`
	Note    string `gorm:"column:note;type:text;not null"`

	// ClockSkew is how far, in seconds, the machine's clock was from the
	// server's at its latest request: negative when it was behind.
	ClockSkew int64 `gorm:"column:clock_skew;not null;default:0"`
	ClockOff  bool  `gorm:"column:clock_off;not null;default:false"`

	Requests  int64     `gorm:"column:requests;not null;default:0"`
	FirstSeen time.Time `gorm:"column:first_seen;not null"`
	LastSeen  time.Time `gorm:"column:last_seen;not null;index:idx_machines_last_seen"`

	Products []MachineProduct `gorm:"foreignKey:MachineID;constraint:OnDelete:CASCADE"`
}

// TableName is declared explicitly so a Go field rename cannot silently rename
// a table.
func (Machine) TableName() string { return "machines" }

// State says whether the machine is active, quiet or lapsed at now.
func (m Machine) State(now time.Time) string {
	return StateAt(m.LastSeen, now)
}

// StateAt says whether something last heard from at last is active, quiet or
// lapsed at now.
func StateAt(last, now time.Time) string {
	since := now.Sub(last)
	switch {
	case since >= ActivationLasts:
		return StateLapsed
	case since > QuietAfter:
		return StateQuiet
	default:
		return StateActive
	}
}

// GoodUntil is when the machine's activation runs out if it does not ask again.
func (m Machine) GoodUntil() time.Time { return m.LastSeen.Add(ActivationLasts) }

// MachineProduct is one product a machine has activated, with what it last
// asked and was answered.
type MachineProduct struct {
	ID        uint64 `gorm:"column:id;primaryKey;autoIncrement"`
	MachineID uint64 `gorm:"column:machine_id;not null;uniqueIndex:uidx_machine_products_sku,priority:1"`
	SKUID     string `gorm:"column:sku_id;size:36;not null;uniqueIndex:uidx_machine_products_sku,priority:2;index:idx_machine_products_sku_id"`
	AppID     string `gorm:"column:app_id;size:36;not null"`
	GroupID   string `gorm:"column:group_id;size:36;not null"`
	CMID      string `gorm:"column:cmid;size:36;not null"`

	// What the latest request said and was answered.
	Protocol      string `gorm:"column:protocol;size:4;not null"`
	LicenseStatus uint32 `gorm:"column:license_status;not null"`
	EPID          string `gorm:"column:epid;size:64;not null"`

	Requests  int64     `gorm:"column:requests;not null;default:0"`
	FirstSeen time.Time `gorm:"column:first_seen;not null"`
	LastSeen  time.Time `gorm:"column:last_seen;not null"`
}

// TableName is declared explicitly so a Go field rename cannot silently rename
// a table.
func (MachineProduct) TableName() string { return "machine_products" }

// GoodUntil is when the product's activation runs out if the machine does not
// ask again.
func (p MachineProduct) GoodUntil() time.Time { return p.LastSeen.Add(ActivationLasts) }
