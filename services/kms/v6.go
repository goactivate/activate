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

package kms

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"fmt"

	"github.com/goactivate/activate/services/kms/kmscrypto"
)

// hwidSize is the length of the hardware id reported to v6 clients.
const hwidSize = 8

// handleV6 answers a Windows 8.1/10/11 or Office 2016+ client.
//
// v6 tightens v5 in three ways: the cipher carries a non-standard round tweak,
// the response is signed with HMAC-SHA256 under a key derived from the request
// timestamp, and a hardware id is included. The response also uses its own
// fresh salt rather than reusing the client's.
func (h *Handler) handleV6(_ context.Context, stub []byte, c *call) ([]byte, error) {
	dec, err := decryptRequest(stub, kmscrypto.KeyV6, kmscrypto.VariantV6)
	if err != nil {
		return nil, err
	}

	respBytes := h.buildResponse(dec.Request, c).Encode()

	salt, err := randomSalt()
	if err != nil {
		return nil, err
	}
	hash := sha256.Sum256(salt)

	keys := xor3(dec.SaltC, dec.DSaltC, salt)
	xorSalts := xor2(dec.SaltC, dec.DSaltC)

	// Settings arrive with a hardware id of the right size: withDefaults sees to it.
	hwid := c.settings.HWID
	c.exchange.HWID = hwid

	message := make([]byte, 0, len(respBytes)+saltSize+sha256.Size+hwidSize+saltSize)
	message = append(message, respBytes...)
	message = append(message, keys...)
	message = append(message, hash[:]...)
	message = append(message, hwid...)
	message = append(message, xorSalts...)

	// The response salt, and its self-decryption, form the MAC prefix. A client
	// that cannot reproduce DSaltS cannot forge the signature.
	saltS, err := randomSalt()
	if err != nil {
		return nil, err
	}
	dSaltS, err := kmscrypto.CBCDecrypt(kmscrypto.KeyV6, kmscrypto.VariantV6, saltS, saltS)
	if err != nil {
		return nil, fmt.Errorf("kms: derive v6 response salt: %w", err)
	}

	mac := hmac.New(sha256.New, kmscrypto.MACKey(dec.Request.RequestTime))
	mac.Write(xor2(saltS, dSaltS))
	mac.Write(message)
	// Only the low 16 bytes of the digest go on the wire.
	signature := mac.Sum(nil)[sha256.Size/2:]

	plain := make([]byte, 0, len(message)+len(signature))
	plain = append(plain, message...)
	plain = append(plain, signature...)

	ciphertext, err := kmscrypto.CBCEncrypt(kmscrypto.KeyV6, kmscrypto.VariantV6, saltS, kmscrypto.PKCS7Pad(plain))
	if err != nil {
		return nil, fmt.Errorf("kms: encrypt v6 response: %w", err)
	}

	return encodeEncryptedResponse(dec.Request, saltS, ciphertext), nil
}
