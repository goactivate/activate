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

import "github.com/gin-gonic/gin"

// RegisterRoutes mounts the machines' paths. A machine is named in its path
// by its name, which is what people know it by and what its page's address
// shows; the name is matched without regard to case, as Windows matches it.
func RegisterRoutes(g *gin.RouterGroup, h *Handler) {
	g.GET("/machines", h.GetMachines)
	g.GET("/machines.csv", h.GetMachinesCSV)
	g.POST("/machines/forget", h.PostForget)
	g.GET("/machines/:name", h.GetMachine)
	g.PUT("/machines/:name/note", h.PutNote)
	g.DELETE("/machines/:name", h.DeleteMachine)
}
