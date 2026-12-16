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

// Package products is the products Activate activates, with their public
// client keys and how many machines have each.
package products

import (
	"github.com/goactivate/activate/services/machines"
	"github.com/goactivate/activate/services/products"
	"github.com/goactivate/activate/services/settings"
)

// Handler serves the products.
type Handler struct {
	catalog  *products.Catalog
	machines *machines.Service
	settings *settings.Service
}

// NewHandler returns the handler.
func NewHandler(catalog *products.Catalog, machinesService *machines.Service, settingsService *settings.Service) *Handler {
	return &Handler{catalog: catalog, machines: machinesService, settings: settingsService}
}

// productResponse is one product.
type productResponse struct {
	SKUID string `json:"sku_id"`
	Name  string `json:"name"`
	// Family is windows, server or office.
	Family string `json:"family"`
	// Group is the activation group, as people say it.
	Group string `json:"group"`
	// Key is the public KMS client key (GVLK) Microsoft publishes for it.
	Key string `json:"key"`
	// ClientsNeeded is how many machines a real KMS host must have counted
	// before it activates this product, and Reported how many Activate
	// tells it there are, as Settings › Server has it now.
	ClientsNeeded int    `json:"clients_needed"`
	Reported      uint32 `json:"reported"`
	Protocol      string `json:"protocol"`
	// Current is false for a version old enough to fold away.
	Current bool `json:"current"`
	// Machines is how many machines here have activated it.
	Machines int64 `json:"machines"`
}
