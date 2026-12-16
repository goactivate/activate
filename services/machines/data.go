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
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/goactivate/activate/db"
	"github.com/goactivate/activate/models"
	"github.com/goactivate/activate/services/events"
)

// Prune deletes requests older than keepDays, and machines the forget rule says
// to forget. It returns how many of each it deleted.
//
// A machine's last request is not lost to this: what a machine last asked and
// was answered is kept with the machine and its products, so its page still
// says when it last renewed, and with what, after its requests are gone.
func (s *Service) Prune(ctx context.Context, keepDays int, forget string, now time.Time) (requests, machines int64, err error) {
	now = now.UTC()
	if keepDays > 0 {
		res := s.db.WithContext(ctx).Where("at < ?", now.AddDate(0, 0, -keepDays)).Delete(&models.Request{})
		if res.Error != nil {
			return 0, 0, fmt.Errorf("delete old requests: %w", res.Error)
		}
		requests = res.RowsAffected
	}

	var cutoff time.Time
	switch forget {
	case models.ForgetLapsed:
		cutoff = now.Add(-models.ActivationLasts)
	case models.ForgetYear:
		cutoff = now.AddDate(-1, 0, 0)
	}
	if !cutoff.IsZero() {
		var ids []uint64
		if err := s.db.WithContext(ctx).Model(&models.Machine{}).Where("last_seen <= ?", cutoff).Pluck("id", &ids).Error; err != nil {
			return requests, 0, fmt.Errorf("find machines to forget: %w", err)
		}
		if machines, err = s.Forget(ctx, ids...); err != nil {
			return requests, 0, err
		}
	}

	if requests > 0 || machines > 0 {
		s.log.Info("old records deleted", "requests", requests, "machines", machines)
	}
	return requests, machines, nil
}

// Rules is what Prune needs to know, read afresh each time it runs so that a
// change on the settings page applies without a restart.
type Rules func(ctx context.Context) (keepDays int, forget string, err error)

// pruneEvery is how often old records are deleted. Deleting by age is cheap
// and does the same whenever it runs, so it runs often rather than at a set
// hour that a server restarted every night might never be up for.
const pruneEvery = time.Hour

// RunPruner deletes old records shortly after it starts and every hour after,
// until ctx ends.
func (s *Service) RunPruner(ctx context.Context, rules Rules) {
	timer := time.NewTimer(time.Minute)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		keep, forget, err := rules(ctx)
		if err == nil {
			_, _, err = s.Prune(ctx, keep, forget, time.Now())
		}
		if err != nil && ctx.Err() == nil {
			s.log.Error("could not delete old records", "error", err)
		}
		timer.Reset(pruneEvery)
	}
}

// DeleteAll deletes every machine and every request. Settings and the identity
// are kept.
func (s *Service) DeleteAll(ctx context.Context) error {
	err := db.WithTx(ctx, s.db, 3, func(tx *gorm.DB) error {
		for _, table := range []any{&models.Request{}, &models.MachineProduct{}, &models.Machine{}} {
			if err := tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(table).Error; err != nil {
				return fmt.Errorf("empty %T: %w", table, err)
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("start over: %w", err)
	}
	s.log.Warn("every machine and request deleted")
	s.changed(events.KindChanged)
	return nil
}

// Backup writes a copy of the whole database, settings and identity included,
// to a file of its own, and returns where it is and what removes it again. The
// copy is consistent as of one moment, and is taken while machines are being
// answered (see db.Backup).
//
// The file is made in the system's temporary directory, which exists in the
// container image for SQLite's own temporary files, and is removed by done
// once it has been sent.
func (s *Service) Backup(ctx context.Context) (path string, done func(), err error) {
	f, err := os.CreateTemp("", "activate-backup-*.db")
	if err != nil {
		return "", nil, fmt.Errorf("make a file for the backup: %w", err)
	}
	path = f.Name()
	done = func() { _ = os.Remove(path) }
	// SQLite writes the copy into a file that is empty, so this one is closed
	// as it was made, and left for it.
	if err := f.Close(); err != nil {
		done()
		return "", nil, fmt.Errorf("make a file for the backup: %w", err)
	}
	if err := db.Backup(ctx, s.db, path); err != nil {
		done()
		return "", nil, err
	}
	return path, done, nil
}

// Size is what the database holds.
type Size struct {
	Machines int64
	Requests int64
	Bytes    int64
}

// Measure returns what the database holds.
func (s *Service) Measure(ctx context.Context) (Size, error) {
	var out Size
	if err := s.db.WithContext(ctx).Model(&models.Machine{}).Count(&out.Machines).Error; err != nil {
		return Size{}, fmt.Errorf("count machines: %w", err)
	}
	if err := s.db.WithContext(ctx).Model(&models.Request{}).Count(&out.Requests).Error; err != nil {
		return Size{}, fmt.Errorf("count requests: %w", err)
	}
	var pages, size int64
	if err := s.db.WithContext(ctx).Raw("PRAGMA page_count").Scan(&pages).Error; err != nil {
		return Size{}, fmt.Errorf("measure the database: %w", err)
	}
	if err := s.db.WithContext(ctx).Raw("PRAGMA page_size").Scan(&size).Error; err != nil {
		return Size{}, fmt.Errorf("measure the database: %w", err)
	}
	out.Bytes = pages * size
	return out, nil
}

// csvWriter writes CSV whose every cell is safe to open in a spreadsheet.
//
// A spreadsheet runs a cell that starts with =, +, - or @ as a formula, and the
// names in these files are whatever a machine on the network chose to send. A
// quote in front makes such a cell text. No cell written here is a negative
// number, so nothing that should be a number is changed.
type csvWriter struct{ *csv.Writer }

func newCSV(w io.Writer) csvWriter { return csvWriter{csv.NewWriter(w)} }

func (c csvWriter) Write(cells []string) error {
	safe := make([]string, len(cells))
	for i, v := range cells {
		if v != "" && strings.ContainsRune("=+-@\t\r", rune(v[0])) {
			v = "'" + v
		}
		safe[i] = v
	}
	return c.Writer.Write(safe)
}

// csvTime is how times are written in the CSV files: RFC 3339, in UTC, which a
// spreadsheet reads and which sorts as text.
func csvTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

// WriteMachinesCSV writes the machines the options select, as CSV, one row for
// each product a machine has (a machine with none has one row with no product).
func (s *Service) WriteMachinesCSV(ctx context.Context, w io.Writer, o ListOptions) error {
	o.Limit, o.Offset = 0, 0
	list, _, err := s.List(ctx, o)
	if err != nil {
		return err
	}
	now := o.Now
	if now.IsZero() {
		now = time.Now()
	}

	cw := newCSV(w)
	_ = cw.Write([]string{"machine", "address", "machine_id", "status", "first_seen", "last_seen", "good_until", "requests", "note", "product", "sku_id", "product_last_renewed", "product_good_until", "protocol"})
	for _, m := range list {
		status := m.State(now)
		if m.ClockOff {
			status = "clock"
		}
		base := []string{m.Name, m.Address, m.CMID, status, csvTime(m.FirstSeen), csvTime(m.LastSeen), csvTime(m.GoodUntil()), strconv.FormatInt(m.Requests, 10), m.Note}
		if len(m.Products) == 0 {
			_ = cw.Write(append(base, "", "", "", "", ""))
			continue
		}
		for _, p := range m.Products {
			_ = cw.Write(append(append([]string{}, base...), s.catalog.Name(p.SKUID), p.SKUID, csvTime(p.LastSeen), csvTime(p.GoodUntil()), p.Protocol))
		}
	}
	cw.Flush()
	return cw.Error()
}

// WriteRequestsCSV writes the requests the filter selects, as CSV, newest first.
func (s *Service) WriteRequestsCSV(ctx context.Context, w io.Writer, f RequestFilter) error {
	f.Limit, f.Offset = 0, 0
	cw := newCSV(w)
	_ = cw.Write([]string{"time", "machine", "address", "result", "product", "sku_id", "protocol", "license_status", "clients_needed", "client_time", "epid", "client_count", "renewal_minutes", "retry_minutes", "hwid", "elapsed_ms"})

	// In batches, so that a year of requests is not held in memory at once.
	const batch = 1000
	for offset := 0; ; offset += batch {
		f.Limit, f.Offset = batch, offset
		list, _, err := s.Requests(ctx, f)
		if err != nil {
			return err
		}
		for _, r := range list {
			product := ""
			if r.SKUID != "" {
				product = s.catalog.Name(r.SKUID)
			}
			clientTime := ""
			if r.ClientTime != nil {
				clientTime = csvTime(*r.ClientTime)
			}
			_ = cw.Write([]string{
				csvTime(r.At), r.MachineName, r.Address, r.Result(), product, r.SKUID, r.Protocol,
				strconv.FormatUint(uint64(r.LicenseStatus), 10), strconv.FormatUint(uint64(r.ClientsNeeded), 10), clientTime,
				r.EPID, strconv.FormatUint(uint64(r.ClientCount), 10), strconv.FormatUint(uint64(r.RenewalInterval), 10),
				strconv.FormatUint(uint64(r.ActivationInterval), 10), r.HWID,
				strconv.FormatFloat(float64(r.ElapsedMicros)/1000, 'f', 1, 64),
			})
		}
		if len(list) < batch {
			break
		}
	}
	cw.Flush()
	return cw.Error()
}
