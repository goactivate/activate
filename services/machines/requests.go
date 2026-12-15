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
	"github.com/goactivate/activate/services/kms"
)

// Ways to narrow the list of requests.
const (
	RequestsAll      = ""
	RequestsWindows  = "windows"
	RequestsOffice   = "office"
	RequestsProblems = "problems"
)

// RequestFilter narrows a list of requests.
type RequestFilter struct {
	Show string
	// Search matches the machine's name, the address and the product's name.
	Search    string
	MachineID uint64
	Since     time.Time
	Limit     int
	Offset    int
}

// Requests returns a page of requests, newest first, and how many match in all.
func (s *Service) Requests(ctx context.Context, f RequestFilter) ([]models.Request, int64, error) {
	q := s.requestsWhere(ctx, f)

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count requests: %w", err)
	}
	if f.Limit > 0 {
		q = q.Limit(f.Limit).Offset(f.Offset)
	}
	var out []models.Request
	if err := q.Order("at DESC").Order("id DESC").Find(&out).Error; err != nil {
		return nil, 0, fmt.Errorf("list requests: %w", err)
	}
	return out, total, nil
}

func (s *Service) requestsWhere(ctx context.Context, f RequestFilter) *gorm.DB {
	q := s.db.WithContext(ctx).Model(&models.Request{})
	switch f.Show {
	case RequestsWindows:
		q = q.Where("app_id = ?", kms.AppWindows.String())
	case RequestsOffice:
		q = q.Where("app_id IN ?", officeApps)
	case RequestsProblems:
		q = q.Where("problem <> ''")
	}
	if f.MachineID != 0 {
		q = q.Where("machine_id = ?", f.MachineID)
	}
	if !f.Since.IsZero() {
		q = q.Where("at >= ?", f.Since.UTC())
	}
	if term := strings.TrimSpace(f.Search); term != "" {
		pattern := likePattern(term)
		cond := `LOWER(machine_name) LIKE ? ESCAPE '\' OR address LIKE ? ESCAPE '\'`
		args := []any{pattern, pattern}
		if skus := s.catalog.SKUsMatching(term); len(skus) > 0 {
			cond += " OR sku_id IN ?"
			args = append(args, skus)
		}
		q = q.Where(cond, args...)
	}
	return q
}

// Request returns one request.
func (s *Service) Request(ctx context.Context, id uint64) (*models.Request, error) {
	var r models.Request
	if err := s.db.WithContext(ctx).Preload("Machine").First(&r, id).Error; err != nil {
		if db.IsNotFound(err) {
			return nil, apierr.NotFound("no request %d", id)
		}
		return nil, fmt.Errorf("look up request %d: %w", id, err)
	}
	return &r, nil
}

// Latest returns the newest KMS requests, with the machines they came from.
func (s *Service) Latest(ctx context.Context, n int) ([]models.Request, error) {
	var out []models.Request
	err := s.db.WithContext(ctx).Preload("Machine").Where("problem <> ?", kms.ProblemNotKMS).
		Order("at DESC").Order("id DESC").Limit(n).Find(&out).Error
	if err != nil {
		return nil, fmt.Errorf("list the latest requests: %w", err)
	}
	return out, nil
}

// LastAt returns when the newest KMS request came, if one has.
func (s *Service) LastAt(ctx context.Context) (time.Time, bool, error) {
	var r models.Request
	err := s.db.WithContext(ctx).Select("id, at").Where("problem <> ?", kms.ProblemNotKMS).
		Order("at DESC").Limit(1).Find(&r).Error
	if err != nil {
		return time.Time{}, false, fmt.Errorf("find the last request: %w", err)
	}
	return r.At, r.ID != 0, nil
}

// Day is the KMS requests of one day.
type Day struct {
	Date    time.Time // midnight, in the location asked for
	Windows int
	Office  int
}

// All is every request of the day.
func (d Day) All() int { return d.Windows + d.Office }

// PerDay returns the KMS requests of each of the last days, up to and including
// today, oldest first. Days are the days of loc, so that "today" is the
// server's today and not UTC's.
func (s *Service) PerDay(ctx context.Context, days int, loc *time.Location, now time.Time) ([]Day, error) {
	today := midnight(now.In(loc))
	first := today.AddDate(0, 0, -(days - 1))

	var rows []struct {
		At    time.Time
		AppID string
	}
	err := s.db.WithContext(ctx).Model(&models.Request{}).Select("at, app_id").
		Where("at >= ? AND problem <> ?", first.UTC(), kms.ProblemNotKMS).
		Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("count requests a day: %w", err)
	}

	out := make([]Day, days)
	for i := range out {
		out[i].Date = first.AddDate(0, 0, i)
	}
	office := map[string]bool{officeApps[0]: true, officeApps[1]: true}
	for _, r := range rows {
		// Days are counted by date rather than by dividing hours, because a
		// day with a clock change in it is 23 or 25 hours long.
		i := daysBetween(first, midnight(r.At.In(loc)))
		if i < 0 || i >= days {
			continue
		}
		if office[r.AppID] {
			out[i].Office++
		} else {
			out[i].Windows++
		}
	}
	return out, nil
}

func midnight(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

// daysBetween counts the calendar days from a to b, both midnights.
func daysBetween(a, b time.Time) int {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	from := time.Date(ay, am, ad, 12, 0, 0, 0, time.UTC)
	to := time.Date(by, bm, bd, 12, 0, 0, 0, time.UTC)
	return int(to.Sub(from).Hours() / 24)
}

// Knock is something on the network that talked to the KMS port without
// speaking KMS.
type Knock struct {
	Address string
	Times   int64
	First   time.Time
	Last    time.Time
}

// Knocks returns what has knocked on the port since a time, most often first.
func (s *Service) Knocks(ctx context.Context, since time.Time) ([]Knock, error) {
	var rows []struct {
		Address string
		Times   int64
		First   string
		Last    string
	}
	err := s.db.WithContext(ctx).Model(&models.Request{}).
		Select("address, COUNT(*) AS times, MIN(at) AS first, MAX(at) AS last").
		Where("problem = ? AND at >= ?", kms.ProblemNotKMS, since.UTC()).
		Group("address").Order("times DESC").Order("address").
		Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("list what knocked on the port: %w", err)
	}
	out := make([]Knock, 0, len(rows))
	for _, r := range rows {
		out = append(out, Knock{Address: r.Address, Times: r.Times, First: parseTime(r.First), Last: parseTime(r.Last)})
	}
	return out, nil
}

// parseTime reads a time SQLite hands back from an aggregate, which arrives as
// text rather than as the time it was stored as.
func parseTime(s string) time.Time {
	for _, layout := range []string{"2006-01-02 15:04:05.999999999-07:00", time.RFC3339Nano, "2006-01-02 15:04:05"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC()
		}
	}
	return time.Time{}
}

// RequestCounts are the figures the pages show about requests.
type RequestCounts struct {
	All      int64
	Windows  int64
	Office   int64
	Problems int64

	Today        int64
	TodayWindows int64
	TodayOffice  int64
}

// CountRequests works out the figures, with today as the day of loc.
func (s *Service) CountRequests(ctx context.Context, loc *time.Location, now time.Time) (RequestCounts, error) {
	start := midnight(now.In(loc)).UTC()
	r := func() *gorm.DB { return s.db.WithContext(ctx).Model(&models.Request{}) }

	var c RequestCounts
	steps := []struct {
		what string
		into *int64
		q    *gorm.DB
	}{
		{"all", &c.All, r()},
		{"Windows", &c.Windows, r().Where("app_id = ?", kms.AppWindows.String())},
		{"Office", &c.Office, r().Where("app_id IN ?", officeApps)},
		{"problem", &c.Problems, r().Where("problem <> ''")},
		{"today's Windows", &c.TodayWindows, r().Where("at >= ? AND app_id = ?", start, kms.AppWindows.String())},
		{"today's Office", &c.TodayOffice, r().Where("at >= ? AND app_id IN ?", start, officeApps)},
	}
	for _, step := range steps {
		if err := step.q.Count(step.into).Error; err != nil {
			return RequestCounts{}, fmt.Errorf("count %s requests: %w", step.what, err)
		}
	}
	c.Today = c.TodayWindows + c.TodayOffice
	return c, nil
}

// Oldest returns when the oldest request kept came, if there is one.
func (s *Service) Oldest(ctx context.Context) (time.Time, bool, error) {
	var r models.Request
	if err := s.db.WithContext(ctx).Select("id, at").Order("at ASC").Limit(1).Find(&r).Error; err != nil {
		return time.Time{}, false, fmt.Errorf("find the oldest request: %w", err)
	}
	return r.At, r.ID != 0, nil
}
