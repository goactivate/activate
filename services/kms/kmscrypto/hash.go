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

import (
	"crypto/sha256"
	"encoding/binary"
)

// V4Hash computes the 16-byte authenticator KMS v4 appends to requests and
// responses.
//
// It is a variant of CMAC-AES-128 with two deliberate differences: the cipher is
// Rijndael with a 160-bit key (11 rounds), and the trailing block is not XORed
// with a generated subkey — CMAC's subkey derivation is only defined when the
// block and key sizes match, which they do not here.
func V4Hash(message []byte) []byte {
	block, err := NewRijndael(KeyV4, VariantStandard)
	if err != nil {
		// KeyV4 is a compile-time constant of valid length; this cannot happen.
		panic(err)
	}

	h := make([]byte, 16)
	full := len(message) >> 4
	rem := len(message) & 0xF

	for i := 0; i < full; i++ {
		for j := 0; j < 16; j++ {
			h[j] ^= message[i*16+j]
		}
		block.Encrypt(h, h)
	}

	// Bit padding: the remaining bytes followed by a single 0x80.
	last := make([]byte, 16)
	copy(last, message[full*16:full*16+rem])
	last[rem] = 0x80

	for j := 0; j < 16; j++ {
		h[j] ^= last[j]
	}
	block.Encrypt(h, h)

	return h
}

// MACKey derives the HMAC-SHA256 key a v6 response is signed with, from the
// client's request timestamp. Binding the key to the timestamp is what stops a
// v6 response being replayed against a later request.
//
// All arithmetic is deliberately mod 2^64: the derivation is defined on 64-bit
// unsigned integers, and Go's uint64 wraps exactly as they do.
func MACKey(requestTime uint64) []byte {
	const (
		c1 = 0x00000022816889BD
		c2 = 0x000000208CBAB5ED
		c3 = 0x3156CD5AC628477A
	)

	seed := (requestTime/c1)*c2 + c3

	var buf [8]byte
	binary.LittleEndian.PutUint64(buf[:], seed)
	sum := sha256.Sum256(buf[:])

	// Only the low 16 bytes of the digest are used as the key.
	return sum[16:]
}
