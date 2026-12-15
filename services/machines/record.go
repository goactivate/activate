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

package machines

import (
	"context"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/goactivate/activate/db"
	"github.com/goactivate/activate/models"
	"github.com/goactivate/activate/services/events"
	"github.com/goactivate/activate/services/kms"
)

// Write writes an exchange down now: the request, and for a KMS request the
// machine it came from and the product it was for.
//
// The server's own self-test is not written down. It is not a machine, and
// testing the server should not add to what the server has to show.
func (s *Service) Write(ctx context.Context, e kms.Exchange) error {
	if e.ClientMachineID == kms.SelfTestMachineID {
		return nil
	}

	req := requestFrom(e)
	if e.Problem == kms.ProblemNotKMS {
		if err := s.db.WithContext(ctx).Create(&req).Error; err != nil {
			return fmt.Errorf("save a request from %s: %w", e.RemoteIP, err)
		}
		s.changed(events.KindRequest)
		return nil
	}

	err := db.WithTx(ctx, s.db, 3, func(tx *gorm.DB) error {
		id, err := upsertMachine(tx, e)
		if err != nil {
			return err
		}
		if err := upsertProduct(tx, id, e); err != nil {
			return err
		}
		req.MachineID = &id
		if err := tx.Create(&req).Error; err != nil {
			return fmt.Errorf("save the request: %w", err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("save a request from %s: %w", e.MachineName, err)
	}
	s.changed(events.KindRequest)
	return nil
}

// machineName is the name a machine is known by. A request always names its
// machine; the id stands in should one ever arrive without.
func machineName(e kms.Exchange) string {
	if name := strings.TrimSpace(e.MachineName); name != "" {
		return name
	}
	return e.ClientMachineID.String()
}

// upsertMachine adds the machine, or brings what is known of it up to date, and
// returns its id. It is one statement, so it cannot race with itself.
func upsertMachine(tx *gorm.DB, e kms.Exchange) (uint64, error) {
	name := machineName(e)
	at := e.At.UTC()
	skew := int64(e.ClockSkew() / time.Second)
	clockOff := e.Problem == kms.ProblemClock

	m := models.Machine{
		NameKey:   strings.ToLower(name),
		Name:      name,
		CMID:      e.ClientMachineID.String(),
		Address:   e.RemoteIP,
		ClockSkew: skew,
		ClockOff:  clockOff,
		Requests:  1,
		FirstSeen: at,
		LastSeen:  at,
	}
	err := tx.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "name_key"}},
		DoUpdates: clause.Assignments(map[string]any{
			"name":       name,
			"cmid":       m.CMID,
			"address":    m.Address,
			"clock_skew": skew,
			"clock_off":  clockOff,
			"requests":   gorm.Expr("requests + 1"),
			"last_seen":  gorm.Expr("MAX(last_seen, excluded.last_seen)"),
		}),
	}).Create(&m).Error
	if err != nil {
		return 0, fmt.Errorf("save machine %s: %w", name, err)
	}

	// Read back rather than trusting the id an upsert reports, which on an
	// update is not the row's id on every driver.
	var id uint64
	if err := tx.Model(&models.Machine{}).Where("name_key = ?", m.NameKey).Select("id").Scan(&id).Error; err != nil {
		return 0, fmt.Errorf("find machine %s: %w", name, err)
	}
	if id == 0 {
		return 0, fmt.Errorf("machine %s was saved but cannot be found", name)
	}
	return id, nil
}

// upsertProduct adds the product to the machine, or brings it up to date.
//
// A machine runs one edition of Windows, so a Windows product replaces any
// other the machine had: a machine upgraded from Windows 10 to Windows 11
// shows Windows 11, not both. Office is different, since Visio and Project sit
// beside Office as products of their own.
func upsertProduct(tx *gorm.DB, machineID uint64, e kms.Exchange) error {
	at := e.At.UTC()
	p := models.MachineProduct{
		MachineID:     machineID,
		SKUID:         e.SKUID.String(),
		AppID:         e.ApplicationID.String(),
		GroupID:       e.KMSCountedID.String(),
		CMID:          e.ClientMachineID.String(),
		Protocol:      e.Protocol,
		LicenseStatus: e.LicenseStatus,
		EPID:          e.EPID,
		Requests:      1,
		FirstSeen:     at,
		LastSeen:      at,
	}
	err := tx.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "machine_id"}, {Name: "sku_id"}},
		DoUpdates: clause.Assignments(map[string]any{
			"app_id":         p.AppID,
			"group_id":       p.GroupID,
			"cmid":           p.CMID,
			"protocol":       p.Protocol,
			"license_status": p.LicenseStatus,
			"epid":           p.EPID,
			"requests":       gorm.Expr("requests + 1"),
			"last_seen":      gorm.Expr("MAX(last_seen, excluded.last_seen)"),
		}),
	}).Create(&p).Error
	if err != nil {
		return fmt.Errorf("save product %s: %w", p.SKUID, err)
	}

	if e.ApplicationID == kms.AppWindows {
		err := tx.Where("machine_id = ? AND app_id = ? AND sku_id <> ?", machineID, p.AppID, p.SKUID).
			Delete(&models.MachineProduct{}).Error
		if err != nil {
			return fmt.Errorf("replace the machine's other Windows: %w", err)
		}
	}
	return nil
}

// requestFrom is the row an exchange is kept as.
func requestFrom(e kms.Exchange) models.Request {
	r := models.Request{
		At:            e.At.UTC(),
		Address:       e.RemoteIP,
		Problem:       e.Problem,
		ElapsedMicros: e.Elapsed.Microseconds(),
	}
	if e.Problem == kms.ProblemNotKMS {
		return r
	}

	r.Protocol = e.Protocol
	r.MachineName = machineName(e)
	r.CMID = e.ClientMachineID.String()
	r.AppID = e.ApplicationID.String()
	r.GroupID = e.KMSCountedID.String()
	r.SKUID = e.SKUID.String()
	r.LicenseStatus = e.LicenseStatus
	r.ClientsNeeded = e.RequiredClientCount
	if !e.ClientTime.IsZero() {
		t := e.ClientTime.UTC()
		r.ClientTime = &t
	}
	r.EPID = e.EPID
	r.ClientCount = e.ClientCount
	r.ActivationInterval = e.ActivationInterval
	r.RenewalInterval = e.RenewalInterval
	if len(e.HWID) > 0 {
		r.HWID = strings.ToUpper(hex.EncodeToString(e.HWID))
	}
	return r
}
