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

// PadLength returns how many zero bytes trail a KMS message body of the given
// length.
//
// This is not ordinary 4-byte alignment padding: the formula always adds a full
// 4 bytes on top of the alignment remainder, so an already-aligned body still
// gains 4. Windows clients reject responses padded any other way.
func PadLength(bodyLength int) int {
	return 4 + (((^bodyLength & 3) + 1) & 3)
}

// Padding returns the trailing zero bytes for a body of the given length.
func Padding(bodyLength int) []byte {
	return make([]byte, PadLength(bodyLength))
}
