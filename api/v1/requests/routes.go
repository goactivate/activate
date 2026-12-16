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

package requests

import "github.com/gin-gonic/gin"

// RegisterRoutes mounts the requests' paths.
func RegisterRoutes(g *gin.RouterGroup, h *Handler) {
	g.GET("/requests", h.GetRequests)
	g.GET("/requests.csv", h.GetRequestsCSV)
	g.GET("/requests/counts", h.GetCounts)
	g.GET("/requests/:id", h.GetRequest)
}
