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
	"bytes"
	"crypto/cipher"
	"fmt"
)

// CBCEncrypt encrypts plaintext under key/variant in CBC mode. len(plaintext)
// must already be a multiple of 16 — call PKCS7Pad first.
func CBCEncrypt(key []byte, variant Variant, iv, plaintext []byte) ([]byte, error) {
	block, err := NewRijndael(key, variant)
	if err != nil {
		return nil, err
	}
	if len(iv) != block.BlockSize() {
		return nil, fmt.Errorf("kmscrypto: iv must be %d bytes, got %d", block.BlockSize(), len(iv))
	}
	if len(plaintext)%block.BlockSize() != 0 {
		return nil, fmt.Errorf("kmscrypto: plaintext of %d bytes is not block-aligned", len(plaintext))
	}

	out := make([]byte, len(plaintext))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(out, plaintext)
	return out, nil
}

// CBCDecrypt decrypts ciphertext under key/variant in CBC mode. No padding is
// stripped; callers that expect PKCS#7 should follow up with PKCS7Unpad.
func CBCDecrypt(key []byte, variant Variant, iv, ciphertext []byte) ([]byte, error) {
	block, err := NewRijndael(key, variant)
	if err != nil {
		return nil, err
	}
	if len(iv) != block.BlockSize() {
		return nil, fmt.Errorf("kmscrypto: iv must be %d bytes, got %d", block.BlockSize(), len(iv))
	}
	if len(ciphertext)%block.BlockSize() != 0 {
		return nil, fmt.Errorf("kmscrypto: ciphertext of %d bytes is not block-aligned", len(ciphertext))
	}

	out := make([]byte, len(ciphertext))
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(out, ciphertext)
	return out, nil
}

// PKCS7Pad appends PKCS#7 padding to a 16-byte boundary. A block-aligned input
// gains a whole extra block, so the padding is always unambiguous.
func PKCS7Pad(data []byte) []byte {
	n := 16 - len(data)%16
	return append(append([]byte{}, data...), bytes.Repeat([]byte{byte(n)}, n)...)
}

// PKCS7Unpad removes PKCS#7 padding, rejecting inputs whose trailer is not
// well-formed.
func PKCS7Unpad(data []byte) ([]byte, error) {
	if len(data) == 0 || len(data)%16 != 0 {
		return nil, fmt.Errorf("kmscrypto: padded data of %d bytes is not block-aligned", len(data))
	}

	n := int(data[len(data)-1])
	if n == 0 || n > 16 || n > len(data) {
		return nil, fmt.Errorf("kmscrypto: invalid padding length %d", n)
	}
	for _, b := range data[len(data)-n:] {
		if int(b) != n {
			return nil, fmt.Errorf("kmscrypto: inconsistent padding bytes")
		}
	}

	return data[:len(data)-n], nil
}
