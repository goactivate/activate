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
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/goactivate/activate/apierr"
	"github.com/goactivate/activate/db"
	"github.com/goactivate/activate/models"
	"github.com/goactivate/activate/services/events"
	"github.com/goactivate/activate/services/kms"
)

// Ways to narrow the list of machines.
const (
	ShowAll    = ""
	ShowOffice = "office" // those with an Office product
	ShowLook   = "look"   // those that need a look: quiet, lapsed, or a clock off
)

// Ways to order the list of machines.
const (
	SortRecent  = ""        // last seen, newest first
	SortOldest  = "oldest"  // last seen, oldest first
	SortName    = "name"    // by name
	SortAddress = "address" // by address
)

// officeApps are the application ids of Office, 2010 and later.
var officeApps = []string{kms.AppOffice.String(), kms.AppOffice2010.String()}

// ListOptions narrows and orders a list of machines.
type ListOptions struct {
	Show string
	// Search matches the name, the address and the machine id.
	Search string
	// Product keeps the machines that have activated the product with this
	// SKU ID, which is how a product's page lists the machines that have it.
	Product string
	Sort    string
	Limit   int
	Offset  int
	// Now is the time the states are worked out at.
	Now time.Time
}

// List returns a page of machines, each with its products, and how many match
// in all.
func (s *Service) List(ctx context.Context, o ListOptions) ([]models.Machine, int64, error) {
	q := s.filtered(ctx, o)

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count machines: %w", err)
	}

	q = ordered(q, o.Sort)
	if o.Limit > 0 {
		q = q.Limit(o.Limit).Offset(o.Offset)
	}
	var out []models.Machine
	if err := q.Preload("Products", productOrder).Find(&out).Error; err != nil {
		return nil, 0, fmt.Errorf("list machines: %w", err)
	}
	return out, total, nil
}

// productOrder lists a machine's products Windows first, then by name of SKU,
// so that the same machine always shows its products in the same order.
func productOrder(tx *gorm.DB) *gorm.DB {
	return tx.Order(fmt.Sprintf("CASE WHEN app_id = '%s' THEN 0 ELSE 1 END", kms.AppWindows)).Order("sku_id")
}

func (s *Service) filtered(ctx context.Context, o ListOptions) *gorm.DB {
	q := s.db.WithContext(ctx).Model(&models.Machine{})
	now := o.Now
	if now.IsZero() {
		now = time.Now()
	}

	switch o.Show {
	case ShowOffice:
		q = q.Where("id IN (?)", s.db.Model(&models.MachineProduct{}).Select("machine_id").Where("app_id IN ?", officeApps))
	case ShowLook:
		q = q.Where("last_seen < ? OR clock_off", now.UTC().Add(-models.QuietAfter))
	}

	if o.Product != "" {
		q = q.Where("id IN (?)", s.db.Model(&models.MachineProduct{}).Select("machine_id").Where("sku_id = ?", strings.ToLower(o.Product)))
	}

	if term := strings.TrimSpace(o.Search); term != "" {
		pattern := likePattern(term)
		q = q.Where(`name_key LIKE ? ESCAPE '\' OR address LIKE ? ESCAPE '\' OR cmid LIKE ? ESCAPE '\'`, pattern, pattern, pattern)
	}
	return q
}

func ordered(q *gorm.DB, sort string) *gorm.DB {
	switch sort {
	case SortOldest:
		return q.Order("last_seen ASC").Order("name_key ASC")
	case SortName:
		return q.Order("name_key ASC")
	case SortAddress:
		// Addresses sort as text, which puts 10.0.0.10 before 10.0.0.9; within
		// a subnet that is still the order people scan in, and it needs nothing
		// cleverer than the index.
		return q.Order("address ASC").Order("name_key ASC")
	default:
		return q.Order("last_seen DESC").Order("name_key ASC")
	}
}

// Get returns the machine with the given name, with its products.
func (s *Service) Get(ctx context.Context, name string) (*models.Machine, error) {
	var m models.Machine
	err := s.db.WithContext(ctx).Preload("Products", productOrder).
		Where("name_key = ?", strings.ToLower(strings.TrimSpace(name))).First(&m).Error
	if err != nil {
		if db.IsNotFound(err) {
			return nil, apierr.NotFound("no machine called %s", name)
		}
		return nil, fmt.Errorf("look up machine %s: %w", name, err)
	}
	return &m, nil
}

// maxNote is the longest note kept. It shows under the machine's name in the
// list, so it is meant to be a line, not a document.
const maxNote = 500

// SetNote replaces a machine's note.
func (s *Service) SetNote(ctx context.Context, id uint64, note string) error {
	note = strings.TrimSpace(note)
	if len([]rune(note)) > maxNote {
		return apierr.Validation("a note may be at most %d characters", maxNote)
	}
	res := s.db.WithContext(ctx).Model(&models.Machine{}).Where("id = ?", id).Update("note", note)
	if res.Error != nil {
		return fmt.Errorf("save the note: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return apierr.NotFound("no machine with id %d", id)
	}
	s.changed(events.KindChanged)
	return nil
}

// Forget deletes machines, with their products and their requests, and returns
// how many it deleted. A forgotten machine that asks again is answered as
// usual, and comes back as new.
func (s *Service) Forget(ctx context.Context, ids ...uint64) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	var n int64
	err := db.WithTx(ctx, s.db, 3, func(tx *gorm.DB) error {
		// Explicitly, rather than trusting ON DELETE CASCADE alone: SQLite
		// only enforces foreign keys on a connection that asked it to.
		if err := tx.Where("machine_id IN ?", ids).Delete(&models.Request{}).Error; err != nil {
			return fmt.Errorf("delete their requests: %w", err)
		}
		if err := tx.Where("machine_id IN ?", ids).Delete(&models.MachineProduct{}).Error; err != nil {
			return fmt.Errorf("delete their products: %w", err)
		}
		res := tx.Where("id IN ?", ids).Delete(&models.Machine{})
		if res.Error != nil {
			return fmt.Errorf("delete the machines: %w", res.Error)
		}
		n = res.RowsAffected
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("forget machines: %w", err)
	}
	if n > 0 {
		s.log.Info("machines forgotten", "count", n)
		s.changed(events.KindChanged)
	}
	return n, nil
}

// Names returns the names of the machines with the given ids, for saying what
// is about to be forgotten.
func (s *Service) Names(ctx context.Context, ids []uint64) ([]string, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var names []string
	err := s.db.WithContext(ctx).Model(&models.Machine{}).Where("id IN ?", ids).Order("name_key").Pluck("name", &names).Error
	if err != nil {
		return nil, fmt.Errorf("look up machines: %w", err)
	}
	return names, nil
}

// Counts are the figures the pages show about machines.
type Counts struct {
	Machines int64
	Active   int64 // asked in the last 14 days
	Quiet    int64
	Lapsed   int64
	ClockOff int64
	Look     int64 // quiet, lapsed or with a clock off
	Office   int64 // with an Office product
	Products int64 // products activated, over every machine
	NewWeek  int64 // first seen in the last 7 days
}

// Count works out the figures at now.
func (s *Service) Count(ctx context.Context, now time.Time) (Counts, error) {
	now = now.UTC()
	quiet := now.Add(-models.QuietAfter)
	lapsed := now.Add(-models.ActivationLasts)
	m := func() *gorm.DB { return s.db.WithContext(ctx).Model(&models.Machine{}) }

	var c Counts
	steps := []struct {
		what string
		into *int64
		q    *gorm.DB
	}{
		{"machines", &c.Machines, m()},
		{"active", &c.Active, m().Where("last_seen >= ?", quiet)},
		{"quiet", &c.Quiet, m().Where("last_seen < ? AND last_seen > ?", quiet, lapsed)},
		{"lapsed", &c.Lapsed, m().Where("last_seen <= ?", lapsed)},
		{"clock", &c.ClockOff, m().Where("clock_off")},
		{"look", &c.Look, m().Where("last_seen < ? OR clock_off", quiet)},
		{"office", &c.Office, s.db.WithContext(ctx).Model(&models.MachineProduct{}).Where("app_id IN ?", officeApps).Distinct("machine_id")},
		{"products", &c.Products, s.db.WithContext(ctx).Model(&models.MachineProduct{})},
		{"new", &c.NewWeek, m().Where("first_seen >= ?", now.Add(-7*24*time.Hour))},
	}
	for _, step := range steps {
		if err := step.q.Count(step.into).Error; err != nil {
			return Counts{}, fmt.Errorf("count %s machines: %w", step.what, err)
		}
	}
	return c, nil
}

// Newest returns the machine first seen most recently, if there is one.
func (s *Service) Newest(ctx context.Context) (*models.Machine, error) {
	var m models.Machine
	err := s.db.WithContext(ctx).Order("first_seen DESC").Limit(1).Find(&m).Error
	if err != nil {
		return nil, fmt.Errorf("find the newest machine: %w", err)
	}
	if m.ID == 0 {
		return nil, nil
	}
	return &m, nil
}

// ClockOff returns the machines whose latest request came with a clock too
// far off, worst first.
func (s *Service) ClockOff(ctx context.Context) ([]models.Machine, error) {
	var out []models.Machine
	err := s.db.WithContext(ctx).Where("clock_off").Order("ABS(clock_skew) DESC").Order("name_key").Find(&out).Error
	if err != nil {
		return nil, fmt.Errorf("list machines with a clock off: %w", err)
	}
	return out, nil
}

// Use is how many machines have activated one product.
//
// The columns are named because GORM's own naming makes SKUID "skuid", which
// is not the column the query selects, and the field would be left empty.
type Use struct {
	SKUID    string `gorm:"column:sku_id"`
	Machines int64  `gorm:"column:machines"`
}

// InUse returns how many machines have each product, most first.
func (s *Service) InUse(ctx context.Context) ([]Use, error) {
	var out []Use
	err := s.db.WithContext(ctx).Model(&models.MachineProduct{}).
		Select("sku_id, COUNT(DISTINCT machine_id) AS machines").
		Group("sku_id").Order("machines DESC").Order("sku_id").
		Scan(&out).Error
	if err != nil {
		return nil, fmt.Errorf("count products in use: %w", err)
	}
	return out, nil
}

// MachinesWith returns the machines that have activated a product, most
// recently seen first.
func (s *Service) MachinesWith(ctx context.Context, sku string, limit int) ([]models.Machine, int64, error) {
	q := s.db.WithContext(ctx).Model(&models.Machine{}).
		Where("id IN (?)", s.db.Model(&models.MachineProduct{}).Select("machine_id").Where("sku_id = ?", sku))
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count machines with %s: %w", sku, err)
	}
	var out []models.Machine
	if err := q.Order("last_seen DESC").Limit(limit).Find(&out).Error; err != nil {
		return nil, 0, fmt.Errorf("list machines with %s: %w", sku, err)
	}
	return out, total, nil
}
