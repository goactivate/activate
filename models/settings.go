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

// What to do with machines that have stopped asking.
const (
	ForgetNever  = "never"
	ForgetLapsed = "lapsed" // when they lapse, 180 days after their last word
	ForgetYear   = "year"   // a year after their last word
)

// Settings is how Activate answers, and what it keeps. There is one row, made
// on the first start; it is a table rather than a file so that the database is
// the one thing to back up.
type Settings struct {
	ID int `gorm:"column:id;primaryKey"`

	// How machines reach the server: filled into the commands on Connect, the
	// script and the DNS record. Address is empty until it is set, and the
	// pages use the address they were opened with in its place.
	Address string `gorm:"column:address;size:255;not null"`
	Port    int    `gorm:"column:port;not null;default:1688"`
	Domain  string `gorm:"column:domain;size:255;not null"`

	// The server's identity: an ePID for each application, and a hardware id
	// in hex.
	EPIDWindows    string `gorm:"column:epid_windows;size:64;not null"`
	EPIDOffice     string `gorm:"column:epid_office;size:64;not null"`
	EPIDOffice2010 string `gorm:"column:epid_office2010;size:64;not null"`
	HWID           string `gorm:"column:hwid;size:16;not null"`
	LCID           int    `gorm:"column:lcid;not null;default:1033"`

	// What machines are told, in minutes, and the count of clients to report:
	// zero for twice what each product needs.
	RenewalInterval    int `gorm:"column:renewal_interval;not null"`
	ActivationInterval int `gorm:"column:activation_interval;not null"`
	ClientCount        int `gorm:"column:client_count;not null;default:0"`

	// What is kept.
	KeepRequestsDays int    `gorm:"column:keep_requests_days;not null;default:90"`
	ForgetMachines   string `gorm:"column:forget_machines;size:16;not null"`

	UpdatedAt time.Time `gorm:"column:updated_at"`
}

// TableName is declared explicitly so a Go field rename cannot silently rename
// a table.
func (Settings) TableName() string { return "settings" }
