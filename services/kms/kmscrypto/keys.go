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

package kmscrypto

// The three fixed keys baked into every KMS client. They are not secrets — they
// ship inside Windows and are published in the protocol reverse-engineering
// literature — but the protocol is entirely dependent on them matching.
var (
	// KeyV4 is 20 bytes: the 160-bit Rijndael key used by the v4 response hash.
	KeyV4 = []byte{
		0x05, 0x3D, 0x83, 0x07, 0xF9, 0xE5, 0xF0, 0x88, 0xEB, 0x5E,
		0xA6, 0x68, 0x6C, 0xF0, 0x37, 0xC7, 0xE4, 0xEF, 0xD2, 0xD6,
	}

	// KeyV5 is the AES-128 key for Windows 8 / Office 2013 era clients.
	KeyV5 = []byte{
		0xCD, 0x7E, 0x79, 0x6F, 0x2A, 0xB2, 0x5D, 0xCB,
		0x55, 0xFF, 0xC8, 0xEF, 0x83, 0x64, 0xC4, 0x70,
	}

	// KeyV6 is the AES-128 key for Windows 8.1+ / Office 2016+ clients. Used
	// with VariantV6.
	KeyV6 = []byte{
		0xA9, 0x4A, 0x41, 0x95, 0xE2, 0x01, 0x43, 0x2D,
		0x9B, 0xCB, 0x46, 0x04, 0x05, 0xD8, 0x4A, 0x21,
	}
)
