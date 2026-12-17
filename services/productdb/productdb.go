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

// Package productdb reads products.json, Activate's list of what it answers
// for: the applications a machine can ask about, the activation groups in each,
// and the editions in each group with their public client keys.
//
// The editions, their names and their keys follow the client keys Microsoft
// publishes. For each application the file also holds the host key a real KMS
// host would have installed and the Windows builds such a host runs, which is
// what an ePID Activate makes up is built from.
//
// The file is compiled into the binary, so a fresh installation needs nothing
// beside it. It is read strictly: a field the code does not know, a key that is
// not a key or an id given twice is an error, because a list that is quietly
// wrong names machines wrongly for as long as nobody notices.
package productdb

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"time"

	"github.com/google/uuid"
)

//go:embed products.json
var builtIn []byte

// Families, as the products page divides them.
const (
	FamilyWindows = "windows"
	FamilyServer  = "server"
	FamilyOffice  = "office"
)

// DB is the product file, read and checked.
type DB struct {
	// Applications are in the file's order, which is the order the products
	// page lists them in: newest first, and within a version the everyday
	// editions before the special ones.
	Applications []Application

	applications map[uuid.UUID]*Application
	editions     map[uuid.UUID]*Edition
}

// Application is what a machine asks to have activated: Windows, Office 2013
// and later, or Office 2010. A real KMS host activates each under a host key of
// its own.
type Application struct {
	ID      uuid.UUID
	Name    string
	HostKey HostKey
	Groups  []Group
}

// HostKey is the host key a real KMS host would have installed for an
// application, and what the host's ePID is made from: the key's group, a serial
// from its range, and a Windows build it installs on.
type HostKey struct {
	// Name is the product the key comes with ("Windows Server 2019").
	Name string
	// Group is the key's group, the second part of an ePID.
	Group int
	// First and Last bound the serials keys of this kind are given.
	First, Last int
	// Released is when the key came out: no host was activated with it before.
	Released time.Time
	// Builds are the Windows builds a host with this key may run.
	Builds []Build
}

// Build is a Windows build a KMS host may run.
type Build struct {
	Number int
	// Platform is the platform id an ePID made on this build starts with.
	Platform int
	Released time.Time
	Name     string
}

// Group is an activation group: the editions a KMS host counts together. A
// machine names its group in every request, beside its own edition.
type Group struct {
	ID uuid.UUID
	// Name is the group as administrators say it ("Windows 10 and 11").
	Name   string
	Family string
	// ClientsNeeded is how many machines a real KMS host must have counted
	// before it activates the group's editions.
	ClientsNeeded int
	// Protocol is the major version of the protocol the group's machines ask
	// in: 4, 5 or 6.
	Protocol int
	// Current is false for a version old enough to fold away.
	Current  bool
	Editions []Edition

	// Application is the application the group belongs to.
	Application *Application
}

// Edition is an edition a machine can be installed as, with its public client
// key.
type Edition struct {
	SKU  uuid.UUID
	Name string
	Key  string

	// Group is the group the edition is counted in.
	Group *Group
}

// Load reads the product file compiled into the binary.
func Load() (*DB, error) {
	return parse(builtIn)
}

// MustLoad is Load for the tests. The file is compiled in and checked by this
// package's own tests, so failing to read it is a broken build, not something a
// test needs to handle.
func MustLoad() *DB {
	db, err := Load()
	if err != nil {
		panic("productdb: " + err.Error())
	}
	return db
}

// Application returns the application with the given id.
func (db *DB) Application(id uuid.UUID) (*Application, bool) {
	a, ok := db.applications[id]
	return a, ok
}

// Edition returns the edition with the given SKU id.
func (db *DB) Edition(sku uuid.UUID) (*Edition, bool) {
	e, ok := db.editions[sku]
	return e, ok
}

// Name returns the name of the edition with the given SKU id or, for one the
// file does not list, the id itself, which is what anyone would search for to
// find out what it is.
func (db *DB) Name(sku uuid.UUID) string {
	if e, ok := db.editions[sku]; ok {
		return e.Name
	}
	return sku.String()
}

// HostKey returns the host key a real KMS host would have for an application.
// An application the file does not list is given the first one's, Windows's: a
// real host would not answer it at all, but Activate answers whatever asks, and
// Windows's host key is the one a KMS host is most likely to have.
func (db *DB) HostKey(app uuid.UUID) HostKey {
	if a, ok := db.applications[app]; ok {
		return a.HostKey
	}
	return db.Applications[0].HostKey
}

// file is the shape of products.json, kept apart from the types above so that
// the file can say things the way a person writes them ("2018-10-02") and the
// code can hold them the way it uses them.
type file struct {
	Builds       []buildFile       `json:"builds"`
	Applications []applicationFile `json:"applications"`
}

type buildFile struct {
	Number   int    `json:"number"`
	Platform int    `json:"platform"`
	Released string `json:"released"`
	Name     string `json:"name"`
}

type applicationFile struct {
	ID      string      `json:"id"`
	Name    string      `json:"name"`
	HostKey hostKeyFile `json:"host_key"`
	Groups  []groupFile `json:"groups"`
}

type hostKeyFile struct {
	Name     string `json:"name"`
	Group    int    `json:"group"`
	Serials  []int  `json:"serials"`
	Released string `json:"released"`
	Builds   []int  `json:"builds"`
}

type groupFile struct {
	ID            string        `json:"id"`
	Name          string        `json:"name"`
	Family        string        `json:"family"`
	ClientsNeeded int           `json:"clients_needed"`
	Protocol      int           `json:"protocol"`
	Current       bool          `json:"current"`
	Editions      []editionFile `json:"editions"`
}

type editionFile struct {
	SKU  string `json:"sku"`
	Key  string `json:"key"`
	Name string `json:"name"`
}

// keyShape is how a product key is written: five groups of five letters and
// digits.
var keyShape = regexp.MustCompile(`^[0-9A-Z]{5}(-[0-9A-Z]{5}){4}$`)

// The widest numbers an ePID has room for: five digits of platform and of
// group, and nine of serial.
const (
	maxPlatform = 99999
	maxGroup    = 99999
	maxSerial   = 999999999
)

// parse reads and checks a product file. Every error names the file and where
// in it the problem is, since whoever reads it is about to go and look.
func parse(body []byte) (*DB, error) {
	var f file
	dec := json.NewDecoder(bytes.NewReader(body))
	// A field the code does not know is an error: a misspelt "clients_neded"
	// that was quietly dropped would be a group that needs no clients.
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return nil, fmt.Errorf("products.json: %w", err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("products.json: there is more after the list")
	}

	builds, err := readBuilds(f.Builds)
	if err != nil {
		return nil, fmt.Errorf("products.json: %w", err)
	}
	if len(f.Applications) == 0 {
		return nil, errors.New("products.json: there are no applications")
	}

	db := &DB{
		Applications: make([]Application, 0, len(f.Applications)),
		applications: make(map[uuid.UUID]*Application, len(f.Applications)),
		editions:     make(map[uuid.UUID]*Edition),
	}
	taken := names{}
	for _, a := range f.Applications {
		app, err := readApplication(a, builds, taken)
		if err != nil {
			return nil, fmt.Errorf("products.json: %w", err)
		}
		db.Applications = append(db.Applications, app)
	}

	// The pointers are taken only now that nothing more is appended to the
	// slices they point into.
	for i := range db.Applications {
		app := &db.Applications[i]
		db.applications[app.ID] = app
		for j := range app.Groups {
			g := &app.Groups[j]
			g.Application = app
			for k := range g.Editions {
				e := &g.Editions[k]
				e.Group = g
				db.editions[e.SKU] = e
			}
		}
	}
	return db, nil
}

func readBuilds(in []buildFile) (map[int]Build, error) {
	builds := make(map[int]Build, len(in))
	for _, b := range in {
		if b.Number <= 0 || b.Name == "" || b.Platform <= 0 || b.Platform > maxPlatform {
			return nil, fmt.Errorf("build %d %q needs a number, a name and a platform of up to five digits", b.Number, b.Name)
		}
		released, err := readDate(b.Released)
		if err != nil {
			return nil, fmt.Errorf("build %d: %w", b.Number, err)
		}
		if _, twice := builds[b.Number]; twice {
			return nil, fmt.Errorf("build %d is listed twice", b.Number)
		}
		builds[b.Number] = Build{Number: b.Number, Platform: b.Platform, Released: released, Name: b.Name}
	}
	return builds, nil
}

func readApplication(a applicationFile, builds map[int]Build, taken names) (Application, error) {
	where := fmt.Sprintf("application %q", a.Name)
	id, ok := readID(a.ID)
	if !ok || a.Name == "" {
		return Application{}, fmt.Errorf("%s needs an id and a name", where)
	}
	if err := taken.claim(a.ID, where); err != nil {
		return Application{}, err
	}
	key, err := readHostKey(a.HostKey, builds)
	if err != nil {
		return Application{}, fmt.Errorf("%s: host key: %w", where, err)
	}
	if len(a.Groups) == 0 {
		return Application{}, fmt.Errorf("%s has no groups", where)
	}

	app := Application{ID: id, Name: a.Name, HostKey: key, Groups: make([]Group, 0, len(a.Groups))}
	for _, g := range a.Groups {
		group, err := readGroup(g, taken)
		if err != nil {
			return Application{}, fmt.Errorf("%s: %w", where, err)
		}
		app.Groups = append(app.Groups, group)
	}
	return app, nil
}

func readHostKey(h hostKeyFile, builds map[int]Build) (HostKey, error) {
	switch {
	case h.Name == "" || h.Group <= 0 || h.Group > maxGroup:
		return HostKey{}, errors.New("it needs a name and a group of up to five digits")
	case len(h.Serials) != 2 || h.Serials[0] < 0 || h.Serials[0] > h.Serials[1] || h.Serials[1] > maxSerial:
		return HostKey{}, errors.New("serials are the first and the last, in that order, of up to nine digits")
	case len(h.Builds) == 0:
		return HostKey{}, errors.New("it lists no builds")
	}
	released, err := readDate(h.Released)
	if err != nil {
		return HostKey{}, err
	}

	key := HostKey{Name: h.Name, Group: h.Group, First: h.Serials[0], Last: h.Serials[1], Released: released}
	for _, n := range h.Builds {
		b, ok := builds[n]
		if !ok {
			return HostKey{}, fmt.Errorf("build %d is not among the builds", n)
		}
		key.Builds = append(key.Builds, b)
	}
	return key, nil
}

func readGroup(g groupFile, taken names) (Group, error) {
	where := fmt.Sprintf("group %q", g.Name)
	id, ok := readID(g.ID)
	switch {
	case !ok || g.Name == "":
		return Group{}, fmt.Errorf("%s needs an id and a name", where)
	case g.Family != FamilyWindows && g.Family != FamilyServer && g.Family != FamilyOffice:
		return Group{}, fmt.Errorf("%s: the family %q is not windows, server or office", where, g.Family)
	case g.ClientsNeeded <= 0:
		return Group{}, fmt.Errorf("%s needs the number of clients it needs", where)
	case g.Protocol < 4 || g.Protocol > 6:
		return Group{}, fmt.Errorf("%s: protocol %d is not 4, 5 or 6", where, g.Protocol)
	case len(g.Editions) == 0:
		return Group{}, fmt.Errorf("%s has no editions", where)
	}
	if err := taken.claim(g.ID, where); err != nil {
		return Group{}, err
	}

	group := Group{
		ID:            id,
		Name:          g.Name,
		Family:        g.Family,
		ClientsNeeded: g.ClientsNeeded,
		Protocol:      g.Protocol,
		Current:       g.Current,
		Editions:      make([]Edition, 0, len(g.Editions)),
	}
	for _, e := range g.Editions {
		edition := fmt.Sprintf("%s: edition %q", where, e.Name)
		sku, ok := readID(e.SKU)
		switch {
		case !ok || e.Name == "":
			return Group{}, fmt.Errorf("%s needs a SKU id and a name", edition)
		case !keyShape.MatchString(e.Key):
			return Group{}, fmt.Errorf("%s: %q is not a product key", edition, e.Key)
		}
		if err := taken.claim(e.SKU, edition); err != nil {
			return Group{}, err
		}
		if err := taken.claim(e.Key, edition); err != nil {
			return Group{}, err
		}
		group.Editions = append(group.Editions, Edition{SKU: sku, Name: e.Name, Key: e.Key})
	}
	return group, nil
}

// readID reads an id written the one way the file writes them, lower case with
// hyphens, so that searching the file for an id a machine sent finds it.
func readID(s string) (uuid.UUID, bool) {
	id, err := uuid.Parse(s)
	return id, err == nil && id.String() == s
}

func readDate(s string) (time.Time, error) {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return time.Time{}, fmt.Errorf("released %q is not a date such as 2018-10-02", s)
	}
	return t, nil
}

// names holds every id and key read so far, and what each names, so that each
// names one thing only. An id given twice would make one of the two products
// impossible to look up.
type names map[string]string

func (n names) claim(name, by string) error {
	if other, ok := n[name]; ok {
		return fmt.Errorf("%s is given to both %s and %s", name, other, by)
	}
	n[name] = by
	return nil
}
