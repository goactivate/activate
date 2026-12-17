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
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"fmt"

	"github.com/goactivate/activate/services/kms/internal/sizes"
	"github.com/goactivate/activate/services/kms/kmscrypto"
	"github.com/goactivate/activate/services/kms/wire"
)

// encryptedMessageOffset is where the salt-prefixed ciphertext starts in a v5 or
// v6 request: past bodyLength1, bodyLength2, versionMinor and versionMajor.
const encryptedMessageOffset = 12

// saltSize is the AES block size, which is also the size of every salt the
// protocol passes around.
const saltSize = 16

// decryptedRequest is a v5/v6 request after decryption: a client salt followed
// by the request proper.
type decryptedRequest struct {
	// SaltC is the salt the client sent in the clear, used as the CBC IV.
	SaltC []byte
	// DSaltC is the first decrypted block. The client derives it the same way,
	// so it acts as a shared secret proving both sides used the right key.
	DSaltC  []byte
	Request *wire.Request
}

// decryptRequest decrypts the encrypted portion of a v5 or v6 request.
//
// The whole message — salt included — is decrypted under the salt as IV, so the
// leading plaintext block is the salt "decrypted against itself". That block is
// DSaltC, which is folded into the response.
func decryptRequest(stub, key []byte, variant kmscrypto.Variant) (*decryptedRequest, error) {
	if len(stub) < encryptedMessageOffset+saltSize {
		return nil, fmt.Errorf("kms: encrypted request is %d bytes, too short", len(stub))
	}

	// The message length comes from the body length rather than the buffer, so
	// the trailing padding is excluded and the ciphertext stays block-aligned.
	bodyLength := int(binary.LittleEndian.Uint32(stub[0:]))
	messageLen := bodyLength - 4 // minus versionMinor and versionMajor

	if messageLen < 2*saltSize || encryptedMessageOffset+messageLen > len(stub) {
		return nil, fmt.Errorf("kms: body length %d does not fit a %d byte request", bodyLength, len(stub))
	}

	message := stub[encryptedMessageOffset : encryptedMessageOffset+messageLen]
	salt := message[:saltSize]

	plain, err := kmscrypto.CBCDecrypt(key, variant, salt, message)
	if err != nil {
		return nil, fmt.Errorf("kms: decrypt request: %w", err)
	}

	plain, err = kmscrypto.PKCS7Unpad(plain)
	if err != nil {
		// Almost always a key/variant mismatch rather than a malformed client.
		return nil, fmt.Errorf("kms: unpad request: %w", err)
	}

	if len(plain) < saltSize+wire.RequestSize {
		return nil, fmt.Errorf("kms: decrypted request is %d bytes, need %d", len(plain), saltSize+wire.RequestSize)
	}

	req, err := wire.DecodeRequest(plain[saltSize:])
	if err != nil {
		return nil, fmt.Errorf("kms: decode request: %w", err)
	}

	// A v5 or v6 request carries its version again inside the encryption.
	// Decrypted with the key of a version it was not sent in, a request comes
	// out as noise, which the padding check lets through about one time in 256;
	// noise that also names the version the request arrived as is about one in
	// sixteen million.
	if outer := binary.LittleEndian.Uint16(stub[10:]); req.VersionMajor != outer {
		return nil, fmt.Errorf("kms: request is version %d inside and %d outside", req.VersionMajor, outer)
	}

	return &decryptedRequest{
		SaltC:   salt,
		DSaltC:  plain[:saltSize],
		Request: req,
	}, nil
}

// handleV5 answers a Windows 8 or Office 2013 client. v5 encrypts with standard
// AES-128-CBC and proves knowledge of the key by echoing a value derived from
// both salts.
func (h *Handler) handleV5(_ context.Context, stub []byte, c *call) ([]byte, error) {
	dec, err := decryptRequest(stub, kmscrypto.KeyV5, kmscrypto.VariantStandard)
	if err != nil {
		return nil, err
	}

	respBytes := h.buildResponse(dec.Request, c).Encode()

	salt, err := randomSalt()
	if err != nil {
		return nil, err
	}
	hash := sha256.Sum256(salt)

	// keys ties the response to both salts and the fresh random one.
	keys := xor3(dec.DSaltC, dec.SaltC, salt)

	plain := make([]byte, 0, len(respBytes)+saltSize+sha256.Size)
	plain = append(plain, respBytes...)
	plain = append(plain, keys...)
	plain = append(plain, hash[:]...)

	ciphertext, err := kmscrypto.CBCEncrypt(kmscrypto.KeyV5, kmscrypto.VariantStandard, dec.SaltC, kmscrypto.PKCS7Pad(plain))
	if err != nil {
		return nil, fmt.Errorf("kms: encrypt v5 response: %w", err)
	}

	// v5 reuses the client's salt as the response IV.
	return encodeEncryptedResponse(dec.Request, dec.SaltC, ciphertext), nil
}

// encodeEncryptedResponse frames a v5 or v6 response around its ciphertext.
func encodeEncryptedResponse(req *wire.Request, salt, ciphertext []byte) []byte {
	bodyLength := 2 + 2 + len(salt) + len(ciphertext)

	out := make([]byte, 0, 12+bodyLength+wire.PadLength(bodyLength))
	out = binary.LittleEndian.AppendUint32(out, sizes.U32(bodyLength))
	out = binary.BigEndian.AppendUint32(out, responseMarker)
	out = binary.LittleEndian.AppendUint32(out, sizes.U32(bodyLength))
	out = binary.LittleEndian.AppendUint16(out, req.VersionMinor)
	out = binary.LittleEndian.AppendUint16(out, req.VersionMajor)
	out = append(out, salt...)
	out = append(out, ciphertext...)
	out = append(out, wire.Padding(bodyLength)...)

	return out
}

// xor3 returns the byte-wise XOR of three equal-length slices.
func xor3(a, b, c []byte) []byte {
	out := make([]byte, len(a))
	for i := range out {
		out[i] = a[i] ^ b[i] ^ c[i]
	}
	return out
}

// xor2 returns the byte-wise XOR of two equal-length slices.
func xor2(a, b []byte) []byte {
	out := make([]byte, len(a))
	for i := range out {
		out[i] = a[i] ^ b[i]
	}
	return out
}

// randomSalt makes a salt, from crypto/rand.
func randomSalt() ([]byte, error) {
	b := make([]byte, saltSize)
	if _, err := rand.Read(b); err != nil {
		return nil, fmt.Errorf("kms: read random bytes: %w", err)
	}
	return b, nil
}
