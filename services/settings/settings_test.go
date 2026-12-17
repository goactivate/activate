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

package settings_test

import (
	"context"
	"regexp"
	"testing"

	"gorm.io/gorm"

	"github.com/goactivate/activate/apierr"
	"github.com/goactivate/activate/migrations"
	"github.com/goactivate/activate/models"
	"github.com/goactivate/activate/services/events"
	"github.com/goactivate/activate/services/kms"
	"github.com/goactivate/activate/services/productdb"
	"github.com/goactivate/activate/services/settings"
	"github.com/goactivate/activate/testsupport"
)

func openDB(t *testing.T) *gorm.DB {
	t.Helper()
	gdb := testsupport.OpenDB(t)
	if err := migrations.Run(gdb); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return gdb
}

func load(t *testing.T, gdb *gorm.DB, broker *events.Broker) *settings.Service {
	t.Helper()
	s := settings.New(gdb, productdb.MustLoad(), broker, testsupport.Logger())
	if err := s.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	return s
}

var hwid = regexp.MustCompile(`^[0-9A-F]{16}$`)

// A new server makes an identity once and keeps it: a KMS host whose ePID
// changed on every start would look like a different host every time.
func TestANewServerKeepsTheIdentityItMakes(t *testing.T) {
	gdb := openDB(t)
	first := load(t, gdb, nil).Get()

	if first.EPIDWindows == "" || first.EPIDOffice == "" || first.EPIDOffice2010 == "" || !hwid.MatchString(first.HWID) {
		t.Fatalf("identity = %+v", first)
	}
	if first.LCID != 1033 || kms.LCIDOf(first.EPIDWindows) != 1033 {
		t.Errorf("language = %d, ePID %s", first.LCID, first.EPIDWindows)
	}
	if again := load(t, gdb, nil).Get(); again.EPIDWindows != first.EPIDWindows || again.HWID != first.HWID {
		t.Errorf("a second start made a new identity: %+v", again)
	}
}

// What KMS answers with comes from the settings, in the form the handler takes.
func TestKMSSettings(t *testing.T) {
	s := load(t, openDB(t), nil)
	row, k := s.Get(), s.KMS()
	if k.EPIDWindows != row.EPIDWindows || len(k.HWID) != 8 ||
		k.RenewalInterval != 10080 || k.ActivationInterval != 120 || k.ClientCount != 0 {
		t.Errorf("KMS() = %+v for %+v", k, row)
	}
}

func TestSaveServerRefuses(t *testing.T) {
	good := settings.ServerInput{Port: 1688, LCID: 1033, RenewalDays: 7, RetryHours: 2}
	tests := []struct {
		name string
		edit func(*settings.ServerInput)
	}{
		{"an address with a scheme", func(in *settings.ServerInput) { in.Address = "http://kms.corp.example" }},
		{"an address that is not a name", func(in *settings.ServerInput) { in.Address = "kms server" }},
		{"port 0", func(in *settings.ServerInput) { in.Port = 0 }},
		{"a port past 65535", func(in *settings.ServerInput) { in.Port = 70000 }},
		{"a domain with a space", func(in *settings.ServerInput) { in.Domain = "corp example" }},
		{"a language not on the list", func(in *settings.ServerInput) { in.LCID = 9999 }},
		{"renewal of no days", func(in *settings.ServerInput) { in.RenewalDays = 0 }},
		{"renewal past 30 days", func(in *settings.ServerInput) { in.RenewalDays = 31 }},
		{"a retry of no hours", func(in *settings.ServerInput) { in.RetryHours = 0 }},
		{"a negative client count", func(in *settings.ServerInput) { in.ClientCount = -1 }},
	}
	s := load(t, openDB(t), nil)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			in := good
			tc.edit(&in)
			err := s.SaveServer(context.Background(), in)
			if e, ok := apierr.As(err); !ok || e.Code != apierr.CodeValidation {
				t.Fatalf("SaveServer(%+v) = %v, want a validation error", in, err)
			}
		})
	}
}

// A new language is written into the ePIDs as well, since a client reads the
// host's language from there; and what is saved is what the next start reads.
func TestSaveServerKeepsWhatItSaves(t *testing.T) {
	gdb := openDB(t)
	broker := events.New()
	sub, cancel := broker.Subscribe()
	defer cancel()
	s := load(t, gdb, broker)

	in := settings.ServerInput{
		Address: "kms.corp.example", Port: 1688, Domain: "corp.example.",
		LCID: 2057, RenewalDays: 3, RetryHours: 1, ClientCount: 30,
	}
	if err := s.SaveServer(context.Background(), in); err != nil {
		t.Fatal(err)
	}
	select {
	case e := <-sub:
		if e.Kind != events.KindChanged {
			t.Errorf("event = %q", e.Kind)
		}
	default:
		t.Error("saving told nobody")
	}

	row := load(t, gdb, nil).Get()
	if row.Address != "kms.corp.example" || row.Domain != "corp.example" || row.ClientCount != 30 ||
		row.RenewalInterval != 3*24*60 || row.ActivationInterval != 60 || row.LCID != 2057 {
		t.Errorf("after a restart, settings = %+v", row)
	}
	for _, epid := range []string{row.EPIDWindows, row.EPIDOffice, row.EPIDOffice2010} {
		if kms.LCIDOf(epid) != 2057 {
			t.Errorf("ePID %s still carries the old language", epid)
		}
	}
}

func TestSaveData(t *testing.T) {
	s := load(t, openDB(t), nil)
	if err := s.SaveData(context.Background(), settings.DataInput{KeepRequestsDays: 7, ForgetMachines: models.ForgetNever}); err == nil {
		t.Error("a retention that is not a choice was saved")
	}
	if err := s.SaveData(context.Background(), settings.DataInput{KeepRequestsDays: 365, ForgetMachines: models.ForgetLapsed}); err != nil {
		t.Fatal(err)
	}
	keep, forget, err := s.Rules(context.Background())
	if err != nil || keep != 365 || forget != models.ForgetLapsed {
		t.Errorf("Rules() = %d, %q, %v", keep, forget, err)
	}
}

func TestNewIdentityKeepsTheLanguage(t *testing.T) {
	s := load(t, openDB(t), nil)
	if err := s.SaveServer(context.Background(), settings.ServerInput{Port: 1688, LCID: 1031, RenewalDays: 7, RetryHours: 2}); err != nil {
		t.Fatal(err)
	}
	before := s.Get()
	if err := s.NewIdentity(context.Background()); err != nil {
		t.Fatal(err)
	}
	after := s.Get()
	if after.EPIDWindows == before.EPIDWindows || after.HWID == before.HWID {
		t.Error("the identity did not change")
	}
	if kms.LCIDOf(after.EPIDWindows) != 1031 {
		t.Errorf("new ePID %s lost the language", after.EPIDWindows)
	}
}

// A refusal names the field it is about, as the forms' JSON names it.
func TestRefusalsNameTheirField(t *testing.T) {
	s := load(t, openDB(t), events.New())
	ctx := context.Background()
	good := settings.ServerInput{Address: "kms.corp.lan", Port: 1688, LCID: 1033, RenewalDays: 7, RetryHours: 2}
	tests := []struct {
		field string
		in    func(settings.ServerInput) settings.ServerInput
	}{
		{"address", func(in settings.ServerInput) settings.ServerInput { in.Address = "http://kms"; return in }},
		{"port", func(in settings.ServerInput) settings.ServerInput { in.Port = 0; return in }},
		{"domain", func(in settings.ServerInput) settings.ServerInput { in.Domain = "not a domain"; return in }},
		{"lcid", func(in settings.ServerInput) settings.ServerInput { in.LCID = 9999; return in }},
		{"renewal_days", func(in settings.ServerInput) settings.ServerInput { in.RenewalDays = 31; return in }},
		{"retry_hours", func(in settings.ServerInput) settings.ServerInput { in.RetryHours = 0; return in }},
		{"client_count", func(in settings.ServerInput) settings.ServerInput { in.ClientCount = -1; return in }},
	}
	for _, tt := range tests {
		t.Run(tt.field, func(t *testing.T) {
			e, ok := apierr.As(s.SaveServer(ctx, tt.in(good)))
			if !ok || e.Details["field"] != tt.field {
				t.Errorf("refusal = %v, want one naming %s", e, tt.field)
			}
		})
	}
	if e, ok := apierr.As(s.SaveData(ctx, settings.DataInput{KeepRequestsDays: 7, ForgetMachines: models.ForgetNever})); !ok || e.Details["field"] != "keep_requests_days" {
		t.Errorf("data refusal = %v", e)
	}
}
