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

package wire

import "github.com/google/uuid"

// KMS carries GUIDs in Windows' native little-endian layout ("bytes_le"), where
// the first three fields are byte-swapped relative to the RFC 4122 big-endian
// form that google/uuid stores internally. Getting this wrong yields UUIDs that
// look plausible but never match the product database.

// UUIDFromLE decodes a 16-byte Windows GUID.
func UUIDFromLE(b []byte) uuid.UUID {
	var u uuid.UUID
	if len(b) < 16 {
		return u
	}

	u[0], u[1], u[2], u[3] = b[3], b[2], b[1], b[0]
	u[4], u[5] = b[5], b[4]
	u[6], u[7] = b[7], b[6]
	copy(u[8:], b[8:16])

	return u
}

// UUIDToLE encodes a UUID into Windows' 16-byte GUID layout.
func UUIDToLE(u uuid.UUID) []byte {
	b := make([]byte, 16)

	b[0], b[1], b[2], b[3] = u[3], u[2], u[1], u[0]
	b[4], b[5] = u[5], u[4]
	b[6], b[7] = u[7], u[6]
	copy(b[8:], u[8:])

	return b
}
