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

package products

import (
	"github.com/gin-gonic/gin"

	"github.com/goactivate/activate/middlewares/response"
	"github.com/goactivate/activate/services/kms"
	"github.com/goactivate/activate/services/products"
)

// GetProducts answers every product, or those whose name, group or key holds
// every word of q, in the order the products page lists them: by family, each
// version newest first.
//
// There is no paging. The catalog is a few hundred products and fixed, and
// the page divides it by family and folds the old versions away itself, which
// it can do without asking again when someone switches family.
func (h *Handler) GetProducts(c *gin.Context) {
	list := h.catalog.All()
	if q := c.Query("q"); q != "" {
		list = h.catalog.Search(q)
	}

	uses, err := h.machines.InUse(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	machinesWith := make(map[string]int64, len(uses))
	for _, u := range uses {
		machinesWith[u.SKUID] = u.Machines
	}
	configured := h.settings.Get().ClientCount

	out := make([]productResponse, 0, len(list))
	for _, p := range list {
		out = append(out, productOf(p, machinesWith[p.SKUID.String()], configured))
	}
	response.Items(c, out)
}

func productOf(p products.Product, machines int64, configured int) productResponse {
	return productResponse{
		SKUID:         p.SKUID.String(),
		Name:          p.Name,
		Family:        p.Family,
		Group:         p.Group,
		Key:           p.Key,
		ClientsNeeded: p.ClientsNeeded,
		Reported:      kms.ClientCountFor(p.ClientsNeeded, configured),
		Protocol:      p.Protocol,
		Current:       p.Current,
		Machines:      machines,
	}
}
