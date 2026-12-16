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

// Package data is Settings › Data's actions on what Activate keeps: how much
// there is, a copy of all of it, and starting over.
package data

import (
	"time"

	"github.com/goactivate/activate/services/machines"
)

// confirmation is what has to be typed to start over. The page asks for it,
// and the server does too, so that nothing but a person who meant it can
// delete every machine with one request.
const confirmation = "start over"

// Handler serves the data's paths.
type Handler struct {
	machines *machines.Service
	// file is the database's path, as DB_NAME has it.
	file string
	// loc is the zone the server keeps its calendar in, for the date in the
	// name of a backup.
	loc *time.Location
}

// NewHandler returns the handler, for the database kept at file.
func NewHandler(machinesService *machines.Service, file string, loc *time.Location) *Handler {
	return &Handler{machines: machinesService, file: file, loc: loc}
}

// dataResponse is what Activate keeps.
type dataResponse struct {
	Machines int64 `json:"machines"`
	Requests int64 `json:"requests"`
	// Oldest is when the oldest request kept came, which says how far back
	// the requests go; null when there are none.
	Oldest *time.Time `json:"oldest"`
	// Bytes is the size of the database.
	Bytes int64 `json:"bytes"`
	// File is where the database is kept, which is what a backup is put in
	// place of to restore it.
	File string `json:"file"`
}

// startOverRequest deletes every machine and request.
type startOverRequest struct {
	Confirm string `json:"confirm" binding:"required"`
}
