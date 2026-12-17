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
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"time"

	"github.com/google/uuid"

	"github.com/goactivate/activate/services/kms/internal/sizes"
	"github.com/goactivate/activate/services/kms/kmscrypto"
	"github.com/goactivate/activate/services/kms/wire"
	"github.com/goactivate/activate/services/productdb"
)

// This file is the client half of the protocol. It exists so the server can be
// exercised end to end without a Windows machine: the test suite drives it, and
// so does the server's own self-test on the overview page.

// DefaultSkuID is Windows 11 Pro, used when no product is specified.
const DefaultSkuID = "2de67392-b7a7-462a-b1ca-108dd189f588"

// RequestOptions describes the activation request to build.
type RequestOptions struct {
	// Version is the KMS protocol version: 4, 5 or 6.
	Version uint16

	// SkuID selects the product. Zero means DefaultSkuID.
	SkuID uuid.UUID

	// ClientMachineID identifies the machine. Zero generates a random one.
	ClientMachineID uuid.UUID

	// MachineName defaults to the local hostname.
	MachineName string

	// LicenseStatus is what the machine reports of its own licence. The zero
	// value is StatusUnlicensed; a machine installed with a volume key and
	// not yet activated reports StatusOOBGrace.
	LicenseStatus wire.LicenseStatus

	// RequiredClientCount defaults to the product's own N-count policy.
	RequiredClientCount uint32

	// ClockOffset is how far the machine's clock is from the real time, which
	// its request carries: a machine whose clock is wrong says the wrong time.
	ClockOffset time.Duration
}

// keyFor returns the protocol key and cipher variant for a version.
func keyFor(version uint16) ([]byte, kmscrypto.Variant, error) {
	switch version {
	case 4:
		return kmscrypto.KeyV4, kmscrypto.VariantStandard, nil
	case 5:
		return kmscrypto.KeyV5, kmscrypto.VariantStandard, nil
	case 6:
		return kmscrypto.KeyV6, kmscrypto.VariantV6, nil
	default:
		return nil, 0, fmt.Errorf("kms: unsupported protocol version %d", version)
	}
}

// NewRequest builds an activation request for the given product.
func NewRequest(db *productdb.DB, opts RequestOptions) (*wire.Request, error) {
	if opts.Version == 0 {
		opts.Version = 6
	}

	skuID := opts.SkuID
	if skuID == (uuid.UUID{}) {
		skuID = uuid.MustParse(DefaultSkuID)
	}

	edition, ok := db.Edition(skuID)
	if !ok {
		return nil, fmt.Errorf("kms: SKU %s is not a product Activate knows", skuID)
	}

	cmid := opts.ClientMachineID
	if cmid == (uuid.UUID{}) {
		cmid = uuid.New()
	}

	name := opts.MachineName
	if name == "" {
		if hostname, err := os.Hostname(); err == nil {
			name = hostname
		} else {
			name = "kms-client"
		}
	}

	count := opts.RequiredClientCount
	if count == 0 {
		// A machine asks for as many clients as its group needs: 25 for Windows,
		// 5 for Windows Server and Office.
		count = sizes.U32(edition.Group.ClientsNeeded)
	}

	return &wire.Request{
		VersionMinor:        0,
		VersionMajor:        opts.Version,
		IsClientVM:          0,
		LicenseStatus:       opts.LicenseStatus,
		GraceTime:           43200,
		ApplicationID:       edition.Group.Application.ID,
		SKUID:               edition.SKU,
		KMSCountedID:        edition.Group.ID,
		ClientMachineID:     cmid,
		RequiredClientCount: count,
		RequestTime:         wire.TimeToFiletime(time.Now().Add(opts.ClockOffset)),
		MachineName:         name,
	}, nil
}

// EncodeRequest serialises a request into the stub bytes for its version.
func EncodeRequest(req *wire.Request) ([]byte, error) {
	body := req.Encode()

	if req.VersionMajor == 4 {
		hash := kmscrypto.V4Hash(body)
		bodyLength := len(body) + len(hash)

		out := make([]byte, 0, 8+bodyLength+wire.PadLength(bodyLength))
		out = binary.LittleEndian.AppendUint32(out, sizes.U32(bodyLength))
		out = binary.LittleEndian.AppendUint32(out, sizes.U32(bodyLength))
		out = append(out, body...)
		out = append(out, hash...)
		out = append(out, wire.Padding(bodyLength)...)
		return out, nil
	}

	key, variant, err := keyFor(req.VersionMajor)
	if err != nil {
		return nil, err
	}

	// The client picks a salt, then encrypts (salt-derived block ‖ request)
	// under that same salt as IV. The first ciphertext block ends up being what
	// the server reads back as the message salt.
	esalt, err := randomSalt()
	if err != nil {
		return nil, err
	}
	dsalt, err := kmscrypto.CBCDecrypt(key, variant, esalt, esalt)
	if err != nil {
		return nil, fmt.Errorf("kms: derive request salt: %w", err)
	}

	plain := make([]byte, 0, saltSize+len(body))
	plain = append(plain, dsalt...)
	plain = append(plain, body...)

	message, err := kmscrypto.CBCEncrypt(key, variant, esalt, kmscrypto.PKCS7Pad(plain))
	if err != nil {
		return nil, fmt.Errorf("kms: encrypt request: %w", err)
	}

	bodyLength := 2 + 2 + len(message)

	out := make([]byte, 0, 12+len(message))
	out = binary.LittleEndian.AppendUint32(out, sizes.U32(bodyLength))
	out = binary.LittleEndian.AppendUint32(out, sizes.U32(bodyLength))
	out = binary.LittleEndian.AppendUint16(out, req.VersionMinor)
	out = binary.LittleEndian.AppendUint16(out, req.VersionMajor)
	out = append(out, message...)
	return out, nil
}

// ResponseDetail is a decoded response plus the extra fields the encrypted
// versions carry.
type ResponseDetail struct {
	Response *wire.Response

	// HWID is only present for v6.
	HWID []byte
	// HMACVerified reports whether the v6 signature checked out. Always false
	// for v4 and v5, which are not signed.
	HMACVerified bool
	// HashVerified reports whether the v4 response hash matched.
	HashVerified bool
}

// DecodeResponse parses a response stub, verifying whatever integrity check the
// version provides. req is the request this answers — needed for the v6 MAC key.
func DecodeResponse(stub []byte, req *wire.Request) (*ResponseDetail, error) {
	if len(stub) < 12 {
		return nil, fmt.Errorf("kms: response stub is %d bytes, too short", len(stub))
	}

	bodyLength := int(binary.LittleEndian.Uint32(stub[0:]))
	if req.VersionMajor == 4 {
		return decodeResponseV4(stub, bodyLength)
	}
	return decodeResponseEncrypted(stub, bodyLength, req)
}

func decodeResponseV4(stub []byte, bodyLength int) (*ResponseDetail, error) {
	// bodyLength1, marker, bodyLength2, then the body.
	const bodyOffset = 12

	if bodyLength < 16 || bodyOffset+bodyLength > len(stub) {
		return nil, fmt.Errorf("kms: v4 body length %d does not fit a %d byte response", bodyLength, len(stub))
	}

	body := stub[bodyOffset : bodyOffset+bodyLength]
	respBytes := body[:len(body)-16]
	hash := body[len(body)-16:]

	resp, err := wire.DecodeResponse(respBytes)
	if err != nil {
		return nil, err
	}

	verified := true
	want := kmscrypto.V4Hash(respBytes)
	for i := range want {
		if want[i] != hash[i] {
			verified = false
			break
		}
	}

	return &ResponseDetail{Response: resp, HashVerified: verified}, nil
}

func decodeResponseEncrypted(stub []byte, bodyLength int, req *wire.Request) (*ResponseDetail, error) {
	// bodyLength1, marker, bodyLength2, versionMinor, versionMajor, salt, ...
	const saltOffset = 16

	key, variant, err := keyFor(req.VersionMajor)
	if err != nil {
		return nil, err
	}

	if saltOffset+saltSize > len(stub) {
		return nil, fmt.Errorf("kms: response is %d bytes, too short for a salt", len(stub))
	}
	salt := stub[saltOffset : saltOffset+saltSize]

	// The ciphertext is what remains of the body after the version fields and
	// the salt; the trailing padding is outside bodyLength.
	cipherLen := bodyLength - 4 - saltSize
	start := saltOffset + saltSize
	if cipherLen <= 0 || start+cipherLen > len(stub) {
		return nil, fmt.Errorf("kms: body length %d does not fit a %d byte response", bodyLength, len(stub))
	}

	plain, err := kmscrypto.CBCDecrypt(key, variant, salt, stub[start:start+cipherLen])
	if err != nil {
		return nil, fmt.Errorf("kms: decrypt response: %w", err)
	}
	plain, err = kmscrypto.PKCS7Unpad(plain)
	if err != nil {
		return nil, fmt.Errorf("kms: unpad response: %w", err)
	}

	resp, err := wire.DecodeResponse(plain)
	if err != nil {
		return nil, err
	}

	detail := &ResponseDetail{Response: resp}

	if req.VersionMajor != 6 {
		return detail, nil
	}

	// v6 trailer: keys(16) hash(32) hwid(8) xorSalts(16) hmac(16).
	respLen, err := wire.EncodedResponseLen(plain)
	if err != nil {
		return nil, err
	}
	const trailerLen = saltSize + sha256.Size + hwidSize + saltSize + 16
	if respLen+trailerLen > len(plain) {
		return nil, fmt.Errorf("kms: v6 response is missing its trailer")
	}

	trailer := plain[respLen:]
	detail.HWID = trailer[saltSize+sha256.Size : saltSize+sha256.Size+hwidSize]

	signed := plain[:respLen+saltSize+sha256.Size+hwidSize+saltSize]
	signature := trailer[saltSize+sha256.Size+hwidSize+saltSize:][:16]

	dSaltS, err := kmscrypto.CBCDecrypt(key, variant, salt, salt)
	if err != nil {
		return nil, err
	}

	detail.HMACVerified = verifyV6Signature(req.RequestTime, xor2(salt, dSaltS), signed, signature)
	return detail, nil
}

// verifyV6Signature recomputes the v6 response MAC and compares it in constant
// time.
func verifyV6Signature(requestTime uint64, prefix, message, signature []byte) bool {
	mac := hmac.New(sha256.New, kmscrypto.MACKey(requestTime))
	mac.Write(prefix)
	mac.Write(message)
	return hmac.Equal(mac.Sum(nil)[sha256.Size/2:], signature)
}
