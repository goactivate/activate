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

// Package script serves /activate.ps1: a PowerShell script a machine runs to
// be activated by Activate, with one command and nobody looking up a key.
//
// It is outside the API's version because its address is typed by people, on
// the machine to activate, and printed in instructions that outlive versions.
package script

import (
	_ "embed"
	"text/template"

	"github.com/goactivate/activate/services/products"
	"github.com/goactivate/activate/services/settings"
)

// The script, with the address, the port and the keys to fill in.
//
//go:embed activate.ps1.tmpl
var source string

var page = template.Must(template.New("activate.ps1").Parse(source))

// Handler serves the script.
type Handler struct {
	settings *settings.Service
	catalog  *products.Catalog
}

// NewHandler returns the handler.
func NewHandler(settingsService *settings.Service, catalog *products.Catalog) *Handler {
	return &Handler{settings: settingsService, catalog: catalog}
}

// fill is what the script is filled in with.
type fill struct {
	// Host and Port are where machines reach Activate's KMS port, and Address
	// the two as the pages write them: the host alone on port 1688.
	Host    string
	Port    int
	Address string
	// TellPort is whether the machine is told the port. On 1688, which a
	// machine told none asks on, it is not.
	TellPort bool
	// Base is where the script was fetched from, for the comment that says
	// how to run it.
	Base        string
	RenewalDays int
	Products    []product
}

// product is a product as the script carries it. Each field is placed
// between single quotes, which is safe because a SKU ID and a key hold only
// letters, digits and hyphens, and a name has its quotes doubled (quoted).
type product struct {
	SKUID string
	Name  string
	Key   string
}
