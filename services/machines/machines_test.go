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

package machines_test

import (
	"bytes"
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/goactivate/activate/apierr"
	"github.com/goactivate/activate/migrations"
	"github.com/goactivate/activate/models"
	"github.com/goactivate/activate/services/events"
	"github.com/goactivate/activate/services/kms"
	"github.com/goactivate/activate/services/machines"
	"github.com/goactivate/activate/services/productdb"
	"github.com/goactivate/activate/services/products"
	"github.com/goactivate/activate/testsupport"
)

// Real identifiers, as Windows and Office send them.
var (
	windowsGroup      = uuid.MustParse("58e2134f-8e11-4d17-9cb2-91069c151148")
	office2013Group   = uuid.MustParse("e6a6f1bf-9d40-40c3-aa9f-c77ba21578c0")
	windowsPro        = uuid.MustParse("2de67392-b7a7-462a-b1ca-108dd189f588")
	windowsEnterprise = uuid.MustParse("73111121-5638-40f6-bc11-f1d7b0d64300")
	officeProPlus2013 = uuid.MustParse("b322da9c-a2e2-4058-9e4e-f59a6970bd69")
)

var noon = time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)

func newService(t *testing.T) (*machines.Service, *events.Broker) {
	t.Helper()
	gdb := testsupport.OpenDB(t)
	if err := migrations.Run(gdb); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	broker := events.New()
	return machines.New(gdb, products.New(productdb.MustLoad()), broker, testsupport.Logger()), broker
}

// windows is a Windows request from name for sku at at.
func windows(name string, sku uuid.UUID, at time.Time) kms.Exchange {
	return kms.Exchange{
		At:                  at,
		RemoteIP:            "10.0.0.21",
		Protocol:            "v6",
		MachineName:         name,
		ClientMachineID:     uuid.MustParse("d1b2c3a4-0000-4000-8000-000000000001"),
		ApplicationID:       kms.AppWindows,
		KMSCountedID:        windowsGroup,
		SKUID:               sku,
		LicenseStatus:       2,
		RequiredClientCount: 25,
		ClientTime:          at,
		EPID:                "06401-00206-551-123456-03-1033-26100.0000-0012026",
		ClientCount:         50,
		ActivationInterval:  120,
		RenewalInterval:     10080,
		HWID:                []byte{0x36, 0x4f, 0x46, 0x3a, 0x88, 0x63, 0xd3, 0x5f},
		Elapsed:             3 * time.Millisecond,
	}
}

func office(name string, at time.Time) kms.Exchange {
	e := windows(name, officeProPlus2013, at)
	e.ApplicationID = kms.AppOffice
	e.KMSCountedID = office2013Group
	e.RequiredClientCount = 5
	return e
}

func write(t *testing.T, s *machines.Service, exchanges ...kms.Exchange) {
	t.Helper()
	for _, e := range exchanges {
		if err := s.Write(context.Background(), e); err != nil {
			t.Fatalf("Write(%s): %v", e.MachineName, err)
		}
	}
}

func onlyMachine(t *testing.T, s *machines.Service) models.Machine {
	t.Helper()
	list, total, err := s.List(context.Background(), machines.ListOptions{Now: noon})
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(list) != 1 {
		t.Fatalf("want one machine, have %d", total)
	}
	return list[0]
}

func TestWriteKeepsTheMachineItsProductAndTheRequest(t *testing.T) {
	s, _ := newService(t)
	write(t, s, windows("DESKTOP-01", windowsPro, noon))

	m := onlyMachine(t, s)
	if m.Name != "DESKTOP-01" || m.Address != "10.0.0.21" || m.Requests != 1 || !m.LastSeen.Equal(noon) {
		t.Errorf("machine = %+v", m)
	}
	if len(m.Products) != 1 || m.Products[0].SKUID != windowsPro.String() {
		t.Fatalf("products = %+v", m.Products)
	}

	reqs, total, err := s.Requests(context.Background(), machines.RequestFilter{})
	if err != nil || total != 1 {
		t.Fatalf("requests = %d, %v", total, err)
	}
	r := reqs[0]
	if r.Result() != models.ResultActivated || r.HWID != "364F463A8863D35F" || r.MachineID == nil || *r.MachineID != m.ID {
		t.Errorf("request = %+v", r)
	}
}

// A machine is known by its name, whatever case it arrives in, and keeps the
// latest spelling.
func TestMachinesAreMatchedByNameIgnoringCase(t *testing.T) {
	s, _ := newService(t)
	write(t, s,
		windows("desktop-01", windowsPro, noon),
		windows("DESKTOP-01", windowsPro, noon.Add(time.Hour)),
	)
	m := onlyMachine(t, s)
	if m.Name != "DESKTOP-01" || m.Requests != 2 || !m.FirstSeen.Equal(noon) {
		t.Errorf("machine = %+v", m)
	}
}

// A machine runs one Windows, so a new edition replaces the old; Office
// products sit beside it.
func TestANewWindowsReplacesTheOldOne(t *testing.T) {
	s, _ := newService(t)
	write(t, s,
		windows("DESKTOP-01", windowsPro, noon),
		office("DESKTOP-01", noon),
		windows("DESKTOP-01", windowsEnterprise, noon.Add(time.Hour)),
	)
	var skus []string
	for _, p := range onlyMachine(t, s).Products {
		skus = append(skus, p.SKUID)
	}
	if len(skus) != 2 || !strings.Contains(strings.Join(skus, " "), windowsEnterprise.String()) ||
		!strings.Contains(strings.Join(skus, " "), officeProPlus2013.String()) {
		t.Errorf("products = %v, want Windows Enterprise and Office", skus)
	}
}

// Requests can be written out of order; when a machine was last seen must not
// go back.
func TestLastSeenNeverGoesBack(t *testing.T) {
	s, _ := newService(t)
	write(t, s,
		windows("DESKTOP-01", windowsPro, noon),
		windows("DESKTOP-01", windowsPro, noon.Add(-time.Hour)),
	)
	if m := onlyMachine(t, s); !m.LastSeen.Equal(noon) {
		t.Errorf("last seen = %v, want %v", m.LastSeen, noon)
	}
}

func TestWhatIsNotAMachineIsNotKeptAsOne(t *testing.T) {
	s, _ := newService(t)

	selfTest := windows("ACTIVATE", windowsPro, noon)
	selfTest.ClientMachineID = kms.SelfTestMachineID
	write(t, s, selfTest, kms.Exchange{At: noon, RemoteIP: "10.0.0.99", Problem: kms.ProblemNotKMS})

	_, total, err := s.List(context.Background(), machines.ListOptions{Now: noon})
	if err != nil || total != 0 {
		t.Fatalf("machines = %d, %v; want none", total, err)
	}
	reqs, n, err := s.Requests(context.Background(), machines.RequestFilter{})
	if err != nil || n != 1 || reqs[0].Result() != models.ResultNotKMS || reqs[0].MachineID != nil {
		t.Fatalf("requests = %+v, %v; want the one that was not KMS, alone", reqs, err)
	}
}

func TestAClockThatIsOffIsMarked(t *testing.T) {
	s, _ := newService(t)
	e := windows("DESKTOP-01", windowsPro, noon)
	e.ClientTime = noon.Add(-5 * time.Hour)
	e.Problem = kms.ProblemClock
	write(t, s, e)

	m := onlyMachine(t, s)
	if !m.ClockOff || m.ClockSkew != -5*3600 {
		t.Errorf("clock off = %v, skew = %d", m.ClockOff, m.ClockSkew)
	}
	counts, err := s.Count(context.Background(), noon)
	if err != nil || counts.ClockOff != 1 || counts.Look != 1 {
		t.Errorf("counts = %+v, %v", counts, err)
	}
}

// Forgetting a machine takes its products and requests with it.
func TestForgetTakesEverythingOfTheMachine(t *testing.T) {
	s, _ := newService(t)
	write(t, s, windows("DESKTOP-01", windowsPro, noon), office("DESKTOP-01", noon))

	if n, err := s.Forget(context.Background(), onlyMachine(t, s).ID); err != nil || n != 1 {
		t.Fatalf("Forget = %d, %v", n, err)
	}
	if _, n, _ := s.Requests(context.Background(), machines.RequestFilter{}); n != 0 {
		t.Errorf("%d requests left behind", n)
	}
	if counts, _ := s.Count(context.Background(), noon); counts.Products != 0 {
		t.Errorf("%d products left behind", counts.Products)
	}
}

func TestPrune(t *testing.T) {
	tests := []struct {
		forget       string
		wantMachines int64
	}{
		{models.ForgetNever, 0},
		{models.ForgetLapsed, 1},
		{models.ForgetYear, 0},
	}
	for _, tc := range tests {
		t.Run(tc.forget, func(t *testing.T) {
			s, _ := newService(t)
			write(t, s,
				windows("OLD-PC", windowsPro, noon.AddDate(0, 0, -200)),
				windows("NEW-PC", windowsPro, noon.AddDate(0, 0, -1)),
			)
			reqs, gone, err := s.Prune(context.Background(), 90, tc.forget, noon)
			if err != nil {
				t.Fatal(err)
			}
			if reqs != 1 || gone != tc.wantMachines {
				t.Errorf("Prune deleted %d requests and %d machines, want 1 and %d", reqs, gone, tc.wantMachines)
			}
		})
	}
}

func TestCountsByState(t *testing.T) {
	s, _ := newService(t)
	write(t, s,
		windows("ACTIVE-PC", windowsPro, noon.AddDate(0, 0, -1)),
		windows("QUIET-PC", windowsPro, noon.AddDate(0, 0, -30)),
		windows("LAPSED-PC", windowsPro, noon.AddDate(0, 0, -181)),
		office("ACTIVE-PC", noon.AddDate(0, 0, -1)),
	)
	c, err := s.Count(context.Background(), noon)
	if err != nil {
		t.Fatal(err)
	}
	want := machines.Counts{Machines: 3, Active: 1, Quiet: 1, Lapsed: 1, Look: 2, Office: 1, Products: 4, NewWeek: 1}
	if c != want {
		t.Errorf("counts = %+v\nwant     %+v", c, want)
	}
}

func TestInUseCountsMachinesForEachProduct(t *testing.T) {
	s, _ := newService(t)
	write(t, s,
		windows("DESKTOP-01", windowsPro, noon),
		windows("DESKTOP-01", windowsPro, noon.Add(time.Minute)),
		windows("DESKTOP-02", windowsPro, noon),
		office("DESKTOP-02", noon),
	)
	uses, err := s.InUse(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := []machines.Use{{SKUID: windowsPro.String(), Machines: 2}, {SKUID: officeProPlus2013.String(), Machines: 1}}
	if len(uses) != len(want) || uses[0] != want[0] || uses[1] != want[1] {
		t.Errorf("in use = %+v, want %+v", uses, want)
	}
}

func TestListSearchesAndFilters(t *testing.T) {
	s, _ := newService(t)
	write(t, s,
		windows("ACCOUNTS-01", windowsPro, noon),
		windows("ACCOUNTS-02", windowsPro, noon.Add(-time.Minute)),
		office("RECEPTION", noon.Add(-2*time.Minute)),
	)
	tests := []struct {
		name string
		opts machines.ListOptions
		want []string
	}{
		{"all, newest first", machines.ListOptions{}, []string{"ACCOUNTS-01", "ACCOUNTS-02", "RECEPTION"}},
		{"by name, any case", machines.ListOptions{Search: "accounts"}, []string{"ACCOUNTS-01", "ACCOUNTS-02"}},
		{"a LIKE wildcard is text", machines.ListOptions{Search: "ACC%02"}, nil},
		{"with Office", machines.ListOptions{Show: machines.ShowOffice}, []string{"RECEPTION"}},
		{"with a product, its SKU ID in any case", machines.ListOptions{Product: strings.ToUpper(windowsPro.String())}, []string{"ACCOUNTS-01", "ACCOUNTS-02"}},
		{"a page", machines.ListOptions{Limit: 1, Offset: 1}, []string{"ACCOUNTS-02"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.opts.Now = noon
			list, _, err := s.List(context.Background(), tc.opts)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, m := range list {
				got = append(got, m.Name)
			}
			if strings.Join(got, ",") != strings.Join(tc.want, ",") {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

// A spreadsheet runs a cell that starts with =, +, - or @ as a formula, so a
// machine that names itself like one must not reach it as one.
func TestCSVCellsCannotBeFormulas(t *testing.T) {
	s, _ := newService(t)
	write(t, s, windows("=HYPERLINK(\"x\")", windowsPro, noon))

	var out bytes.Buffer
	if err := s.WriteMachinesCSV(context.Background(), &out, machines.ListOptions{Now: noon}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `"'=HYPERLINK(""x"")"`) {
		t.Errorf("CSV = %q, want the name defused with a leading quote", out.String())
	}
}

// Started, the service writes in the background; stopping it writes whatever
// is still waiting, and says so to anyone listening.
func TestStopWritesWhatIsWaiting(t *testing.T) {
	s, broker := newService(t)
	sub, cancel := broker.Subscribe()
	defer cancel()

	s.Start()
	for i := range 20 {
		s.Record(context.Background(), windows("PC-"+string(rune('A'+i)), windowsPro, noon))
	}
	ctx, done := context.WithTimeout(context.Background(), 10*time.Second)
	defer done()
	if err := s.Stop(ctx); err != nil {
		t.Fatal(err)
	}

	if _, total, err := s.List(context.Background(), machines.ListOptions{Now: noon}); err != nil || total != 20 {
		t.Fatalf("machines = %d, %v; want 20", total, err)
	}
	select {
	case e := <-sub:
		if e.Kind != events.KindRequest {
			t.Errorf("event = %q, want %q", e.Kind, events.KindRequest)
		}
	default:
		t.Error("nothing was told about the new requests")
	}
}

// Days are the server's days, not UTC's: a request late in the evening counts
// on that evening's date.
func TestPerDayCountsTheServersCalendarDays(t *testing.T) {
	s, _ := newService(t)
	est := time.FixedZone("EST", -5*3600)
	write(t, s,
		windows("LATE-PC", windowsPro, time.Date(2026, 12, 17, 3, 0, 0, 0, time.UTC)),  // the 16th, 22:00 EST
		windows("EARLY-PC", windowsPro, time.Date(2026, 12, 17, 6, 0, 0, 0, time.UTC)), // the 17th, 01:00 EST
		office("EARLY-PC", noon),
		kms.Exchange{At: noon, RemoteIP: "10.0.0.99", Problem: kms.ProblemNotKMS},
	)
	days, err := s.PerDay(context.Background(), 2, est, noon)
	if err != nil {
		t.Fatal(err)
	}
	if len(days) != 2 || days[0].Date.Day() != 16 || days[1].Date.Day() != 17 {
		t.Fatalf("days = %+v", days)
	}
	if days[0].Windows != 1 || days[0].Office != 0 || days[1].Windows != 1 || days[1].Office != 1 {
		t.Errorf("counts = %+v", days)
	}

	counts, err := s.CountRequests(context.Background(), est, noon)
	if err != nil {
		t.Fatal(err)
	}
	if counts.All != 4 || counts.Windows != 2 || counts.Office != 1 || counts.Problems != 1 || counts.Today != 2 {
		t.Errorf("request counts = %+v", counts)
	}
}

// Times read back from an aggregate arrive as text, in the format they were
// written in, fractions of a second included.
func TestKnocksAreGroupedByAddress(t *testing.T) {
	s, _ := newService(t)
	first := noon.Add(1500 * time.Millisecond)
	last := noon.Add(time.Hour + 250*time.Millisecond)
	write(t, s,
		kms.Exchange{At: first, RemoteIP: "10.0.0.99", Problem: kms.ProblemNotKMS},
		kms.Exchange{At: last, RemoteIP: "10.0.0.99", Problem: kms.ProblemNotKMS},
		kms.Exchange{At: noon, RemoteIP: "10.0.0.98", Problem: kms.ProblemNotKMS},
	)
	knocks, err := s.Knocks(context.Background(), noon.Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if len(knocks) != 2 || knocks[0].Address != "10.0.0.99" || knocks[0].Times != 2 {
		t.Fatalf("knocks = %+v", knocks)
	}
	if !knocks[0].First.Equal(first) || !knocks[0].Last.Equal(last) {
		t.Errorf("first, last = %v, %v; want %v, %v", knocks[0].First, knocks[0].Last, first, last)
	}
}

func TestGetAndNote(t *testing.T) {
	s, _ := newService(t)
	write(t, s, windows("DESKTOP-01", windowsPro, noon))
	ctx := context.Background()

	m, err := s.Get(ctx, "desktop-01")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get(ctx, "NOWHERE"); !isCode(err, apierr.CodeNotFound) {
		t.Errorf("Get of an unknown machine = %v, want not found", err)
	}
	if err := s.SetNote(ctx, m.ID, strings.Repeat("x", 501)); !isCode(err, apierr.CodeValidation) {
		t.Errorf("a 501-character note = %v, want a validation error", err)
	}
	if err := s.SetNote(ctx, m.ID, "  Reception, by the door  "); err != nil {
		t.Fatal(err)
	}
	if m, _ = s.Get(ctx, "DESKTOP-01"); m.Note != "Reception, by the door" {
		t.Errorf("note = %q", m.Note)
	}
}

func TestMeasureAndStartOver(t *testing.T) {
	s, _ := newService(t)
	write(t, s, windows("DESKTOP-01", windowsPro, noon), office("DESKTOP-01", noon))
	ctx := context.Background()

	size, err := s.Measure(ctx)
	if err != nil || size.Machines != 1 || size.Requests != 2 || size.Bytes <= 0 {
		t.Fatalf("Measure = %+v, %v", size, err)
	}
	if err := s.DeleteAll(ctx); err != nil {
		t.Fatal(err)
	}
	if size, _ = s.Measure(ctx); size.Machines != 0 || size.Requests != 0 {
		t.Errorf("after starting over: %+v", size)
	}
}

func isCode(err error, code apierr.Code) bool {
	e, ok := apierr.As(err)
	return ok && e.Code == code
}

func TestBackupIsTheWholeDatabase(t *testing.T) {
	s, _ := newService(t)
	write(t, s, windows("DESKTOP-01", windowsPro, noon))

	path, done, err := s.Backup(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Size() == 0 {
		t.Fatalf("the backup is %v, %v", info, err)
	}
	done()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("the backup is still there after done: %v", err)
	}
}
