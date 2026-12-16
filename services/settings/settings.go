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

// Package settings owns the settings table: how Activate answers machines, what
// it tells them, and what it keeps.
//
// There is one row. It is made on the first start, with a new identity, and
// read into memory; the KMS handler reads that copy for every request, so a
// change saved on the settings page applies to the very next request, with no
// restart and no query on the KMS path.
package settings

import (
	"context"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/goactivate/activate/apierr"
	"github.com/goactivate/activate/db"
	"github.com/goactivate/activate/models"
	"github.com/goactivate/activate/services/events"
	"github.com/goactivate/activate/services/kms"
	"github.com/goactivate/activate/services/productdb"
)

// rowID is the id of the one row.
const rowID = 1

// Language is a language the ePIDs can carry.
type Language struct {
	LCID int
	Name string
}

// Languages are the languages offered for the ePIDs. A real host's ePID carries
// the language of the Windows it runs on; nothing checks it, so these are the
// common ones rather than every language Windows has.
var Languages = []Language{
	{1033, "English (United States)"},
	{2057, "English (United Kingdom)"},
	{1031, "German (Germany)"},
	{1036, "French (France)"},
	{3082, "Spanish (Spain)"},
	{1040, "Italian (Italy)"},
	{1043, "Dutch (Netherlands)"},
	{1046, "Portuguese (Brazil)"},
	{1041, "Japanese (Japan)"},
	{2052, "Chinese (Simplified)"},
}

// Choices offered for what is kept.
var (
	KeepRequestsChoices = []int{30, 90, 180, 365}
	ForgetChoices       = []string{models.ForgetNever, models.ForgetLapsed, models.ForgetYear}
)

// Service owns the settings table.
type Service struct {
	db       *gorm.DB
	products *productdb.DB
	events   *events.Broker
	log      *slog.Logger

	current atomic.Pointer[models.Settings]
}

// New returns a service over gdb. Call Load before anything else.
func New(gdb *gorm.DB, products *productdb.DB, broker *events.Broker, log *slog.Logger) *Service {
	if broker == nil {
		broker = events.New()
	}
	return &Service{db: gdb, products: products, events: broker, log: log.With("component", "settings")}
}

// Load reads the settings into memory, making them on the first start.
func (s *Service) Load(ctx context.Context) error {
	var row models.Settings
	err := s.db.WithContext(ctx).First(&row, rowID).Error
	if db.IsNotFound(err) {
		row = s.defaults()
		// DO NOTHING, so that if two processes start on the same file at once
		// they keep one identity between them rather than failing.
		if err := s.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&row).Error; err != nil {
			return fmt.Errorf("make the settings: %w", err)
		}
		if err := s.db.WithContext(ctx).First(&row, rowID).Error; err != nil {
			return fmt.Errorf("read the settings back: %w", err)
		}
		s.log.Info("made a new identity", "epid_windows", row.EPIDWindows, "hwid", row.HWID)
	} else if err != nil {
		return fmt.Errorf("read the settings: %w", err)
	}
	s.current.Store(&row)
	return nil
}

// defaults are the settings of a new server: Windows' own intervals, enough
// clients always, requests kept for 90 days, and a new identity.
func (s *Service) defaults() models.Settings {
	id := kms.NewIdentity(s.products, kms.DefaultLCID)
	return models.Settings{
		ID:                 rowID,
		Port:               kms.DefaultPort,
		EPIDWindows:        id.EPIDWindows,
		EPIDOffice:         id.EPIDOffice,
		EPIDOffice2010:     id.EPIDOffice2010,
		HWID:               strings.ToUpper(hex.EncodeToString(id.HWID)),
		LCID:               kms.DefaultLCID,
		RenewalInterval:    kms.DefaultRenewalInterval,
		ActivationInterval: kms.DefaultActivationInterval,
		KeepRequestsDays:   90,
		ForgetMachines:     models.ForgetNever,
	}
}

// Get returns the settings.
func (s *Service) Get() models.Settings {
	if row := s.current.Load(); row != nil {
		return *row
	}
	return s.defaults()
}

// KMS returns the settings the KMS handler answers with. It is the handler's
// kms.SettingsSource, so it reads only memory.
func (s *Service) KMS() kms.Settings {
	row := s.Get()
	hwid, err := hex.DecodeString(row.HWID)
	if err != nil {
		hwid = nil // the handler makes one up rather than answering with none
	}
	return kms.Settings{
		EPIDWindows:        row.EPIDWindows,
		EPIDOffice:         row.EPIDOffice,
		EPIDOffice2010:     row.EPIDOffice2010,
		HWID:               hwid,
		ClientCount:        row.ClientCount,
		ActivationInterval: row.ActivationInterval,
		RenewalInterval:    row.RenewalInterval,
	}
}

// Rules returns what the pruner needs: how long to keep requests, and when to
// forget machines.
func (s *Service) Rules(context.Context) (int, string, error) {
	row := s.Get()
	return row.KeepRequestsDays, row.ForgetMachines, nil
}

// save writes the row and makes it the one answered with.
func (s *Service) save(ctx context.Context, row models.Settings, what string) error {
	row.ID = rowID
	row.UpdatedAt = time.Now().UTC()
	if err := s.db.WithContext(ctx).Save(&row).Error; err != nil {
		return fmt.Errorf("save the settings: %w", err)
	}
	s.current.Store(&row)
	s.log.Info("settings saved", "what", what)
	s.events.Publish(events.Event{Kind: events.KindChanged})
	return nil
}

// ServerInput is the settings › server form.
type ServerInput struct {
	Address string
	Port    int
	Domain  string
	LCID    int

	RenewalDays int
	RetryHours  int
	// ClientCount is zero for always enough, and a number for a fixed count.
	ClientCount int
}

// The ranges Windows accepts for the intervals it is told, in minutes: from 15
// minutes to 30 days. Outside them a client ignores the value.
const (
	minInterval = 15
	maxInterval = 30 * 24 * 60
)

var hostname = regexp.MustCompile(`^(?i)[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?(\.[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)*\.?$`)

// field names the field of the settings forms a refusal is about, as the
// forms' JSON names it, so a page can say what went wrong under that field.
func field(name string) map[string]any { return map[string]any{"field": name} }

// SaveServer saves how machines reach the server and what they are told.
func (s *Service) SaveServer(ctx context.Context, in ServerInput) error {
	row := s.Get()

	address := strings.TrimSpace(in.Address)
	switch {
	case strings.Contains(address, "://"):
		return apierr.Validation("the address is a name or an IP address alone, without %s", address[:strings.Index(address, "://")+3]).WithDetails(field("address"))
	case address != "" && net.ParseIP(strings.Trim(address, "[]")) == nil && !hostname.MatchString(address):
		return apierr.Validation("%q is not a name or an IP address", address).WithDetails(field("address"))
	}
	if in.Port < 1 || in.Port > 65535 {
		return apierr.Validation("the port is a number from 1 to 65535").WithDetails(field("port"))
	}
	domain := strings.Trim(strings.TrimSpace(in.Domain), ".")
	if domain != "" && !hostname.MatchString(domain) {
		return apierr.Validation("%q is not a DNS domain", domain).WithDetails(field("domain"))
	}
	if !slices.ContainsFunc(Languages, func(l Language) bool { return l.LCID == in.LCID }) && in.LCID != row.LCID {
		return apierr.Validation("choose a language from the list").WithDetails(field("lcid"))
	}
	renewal, retry := in.RenewalDays*24*60, in.RetryHours*60
	if renewal < minInterval || renewal > maxInterval {
		return apierr.Validation("renew every is from 1 to 30 days").WithDetails(field("renewal_days"))
	}
	if retry < minInterval || retry > maxInterval {
		return apierr.Validation("retry every is from 1 to 720 hours").WithDetails(field("retry_hours"))
	}
	if in.ClientCount < 0 || in.ClientCount > 10000 {
		return apierr.Validation("the number of clients is from 1 to 10000").WithDetails(field("client_count"))
	}

	row.Address = strings.Trim(address, "[]")
	row.Port = in.Port
	row.Domain = domain
	if in.LCID != row.LCID {
		row.EPIDWindows = kms.WithLCID(row.EPIDWindows, in.LCID)
		row.EPIDOffice = kms.WithLCID(row.EPIDOffice, in.LCID)
		row.EPIDOffice2010 = kms.WithLCID(row.EPIDOffice2010, in.LCID)
		row.LCID = in.LCID
	}
	row.RenewalInterval = renewal
	row.ActivationInterval = retry
	row.ClientCount = in.ClientCount
	return s.save(ctx, row, "server")
}

// DataInput is the settings › data form.
type DataInput struct {
	KeepRequestsDays int
	ForgetMachines   string
}

// SaveData saves what is kept.
func (s *Service) SaveData(ctx context.Context, in DataInput) error {
	if !slices.Contains(KeepRequestsChoices, in.KeepRequestsDays) {
		return apierr.Validation("choose how long to keep requests from the list").WithDetails(field("keep_requests_days"))
	}
	if !slices.Contains(ForgetChoices, in.ForgetMachines) {
		return apierr.Validation("choose when to forget machines from the list").WithDetails(field("forget_machines"))
	}
	row := s.Get()
	row.KeepRequestsDays = in.KeepRequestsDays
	row.ForgetMachines = in.ForgetMachines
	return s.save(ctx, row, "data")
}

// NewIdentity makes new ePIDs and a new hardware id, in the language the
// current ones carry, and answers with them from the next request.
func (s *Service) NewIdentity(ctx context.Context) error {
	row := s.Get()
	id := kms.NewIdentity(s.products, row.LCID)
	row.EPIDWindows = id.EPIDWindows
	row.EPIDOffice = id.EPIDOffice
	row.EPIDOffice2010 = id.EPIDOffice2010
	row.HWID = strings.ToUpper(hex.EncodeToString(id.HWID))
	return s.save(ctx, row, "identity")
}
