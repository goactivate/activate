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
	"crypto/aes"
	"encoding/hex"
	"testing"
)

// Every expected value below is a known answer and must not change: a client
// that disagrees with the server about any of these silently fails to activate.

func mustHex(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatalf("bad hex %q: %v", s, err)
	}
	return b
}

func assertHex(t *testing.T, name string, got []byte, want string) {
	t.Helper()
	if g := hex.EncodeToString(got); g != want {
		t.Errorf("%s:\n got %s\nwant %s", name, g, want)
	}
}

var testBlock = []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}

func TestKeyScheduleV4(t *testing.T) {
	// A 20-byte key expands to 192 bytes across 11 rounds.
	want := "053d8307f9e5f088eb5ea6686cf037c7e4efd2d6db88756e226d85e6c933238e" +
		"a5c31449412cc69fa83caeed8a512b0b43620885e6a11ccca78dda53f16b43b1" +
		"7b3a68ba3858603fdef97cf37974a6a06b4fa3071075cbbd282dab82f6d4d771" +
		"8fa071d19bec9d748b9956c9a3b4fd4b55602a3adac05beb01d574238a4c22ea" +
		"29f8dfa17c98f59ba658ae702b312507a17d07ed8885d84cf41d2dd7524583a7" +
		"c5dd790764a07eeaec25a6a618388b714a7d08d621ed8fd1454df13ba968579d"
	assertHex(t, "expandKey(v4)", expandKey(KeyV4, 16*12), want)
}

func TestRijndael160(t *testing.T) {
	c, err := NewRijndael(KeyV4, VariantStandard)
	if err != nil {
		t.Fatalf("NewRijndael: %v", err)
	}

	out := make([]byte, 16)
	c.Encrypt(out, testBlock)
	assertHex(t, "encrypt", out, "28916e4a0ee525b42cf393cae0f4dc9a")

	back := make([]byte, 16)
	c.Decrypt(back, out)
	if !bytes.Equal(back, testBlock) {
		t.Errorf("decrypt did not invert encrypt: got %x", back)
	}
}

// TestStandardVariantMatchesAES pins the 128-bit standard path to crypto/aes.
// If this fails, the state transposition in load/store is wrong and every
// version is affected.
func TestStandardVariantMatchesAES(t *testing.T) {
	ours, err := NewRijndael(KeyV5, VariantStandard)
	if err != nil {
		t.Fatalf("NewRijndael: %v", err)
	}
	std, err := aes.NewCipher(KeyV5)
	if err != nil {
		t.Fatalf("aes.NewCipher: %v", err)
	}

	a, b := make([]byte, 16), make([]byte, 16)
	ours.Encrypt(a, testBlock)
	std.Encrypt(b, testBlock)

	if !bytes.Equal(a, b) {
		t.Errorf("diverged from crypto/aes:\n ours %x\n  std %x", a, b)
	}
	assertHex(t, "encrypt", a, "8d77cb43633c62cbe1d15d570c23dc75")
}

func TestRijndaelV6Variant(t *testing.T) {
	c, err := NewRijndael(KeyV6, VariantV6)
	if err != nil {
		t.Fatalf("NewRijndael: %v", err)
	}

	out := make([]byte, 16)
	c.Encrypt(out, testBlock)
	assertHex(t, "encrypt", out, "ca89ca11b2c4e77a94e806af17136b38")

	c.Decrypt(out, testBlock)
	assertHex(t, "decrypt", out, "7c49a81964119e65c24b99a098afe453")

	// The tweak must not break invertibility.
	enc, back := make([]byte, 16), make([]byte, 16)
	c.Encrypt(enc, testBlock)
	c.Decrypt(back, enc)
	if !bytes.Equal(back, testBlock) {
		t.Errorf("v6 decrypt did not invert encrypt: got %x", back)
	}
}

// TestV6DiffersFromStandard guards against the tweak being silently dropped —
// without it the two variants would produce identical output and v6 clients
// would fail to activate for a non-obvious reason.
func TestV6DiffersFromStandard(t *testing.T) {
	std, _ := NewRijndael(KeyV6, VariantStandard)
	v6, _ := NewRijndael(KeyV6, VariantV6)

	a, b := make([]byte, 16), make([]byte, 16)
	std.Encrypt(a, testBlock)
	v6.Encrypt(b, testBlock)

	if bytes.Equal(a, b) {
		t.Error("v6 variant produced standard AES output; the round tweak is not being applied")
	}
}

func TestV4Hash(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", "d144963029e2bd12f9970c9f52b27f09"},
		{"short", "68656c6c6f", "dce8898bab1fb6af4a8a5ddee112732b"},
		{"exact block", "000102030405060708090a0b0c0d0e0f", "bc8d323f3fd2fbed498edb35a1042378"},
		{
			"multi block",
			"000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f" +
				"202122232425262728292a2b2c2d2e2f303132333435363738393a3b3c3d3e3f" +
				"404142434445",
			"ecf0359c07bf321c9fc1532f41f8f9a8",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertHex(t, "V4Hash", V4Hash(mustHex(t, tc.in)), tc.want)
		})
	}
}

func TestMACKey(t *testing.T) {
	cases := []struct {
		name string
		in   uint64
		want string
	}{
		// Timestamps below c1 divide to zero, so both collapse to the same key.
		{"zero", 0, "ac0c6f55aa8cabc264c0642eb961540a"},
		{"one", 1, "ac0c6f55aa8cabc264c0642eb961540a"},
		{"realistic filetime", 132537960000000000, "7097938083cd61fce831f798d59c07c6"},
		// Exercises the mod-2^64 wraparound in the seed computation.
		{"max uint64", 0xFFFFFFFFFFFFFFFF, "46cd4b2281206270568494700e8d473a"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			key := MACKey(tc.in)
			if len(key) != 16 {
				t.Fatalf("MACKey returned %d bytes, want 16", len(key))
			}
			assertHex(t, "MACKey", key, tc.want)
		})
	}
}

func TestCBCV6(t *testing.T) {
	iv := mustHex(t, "11111111111111111111111111111111")
	pt := mustHex(t, "54686520717569636b2062726f776e20666f78206a756d7073206f76657220746865206c617a7920646f672121030303")
	want := "2808262c7bae054effdb8c6ba9a061d3febe260b1c408edfb3ddb2661373ff26968c248d359ab65017fc5abc886be20e"

	ct, err := CBCEncrypt(KeyV6, VariantV6, iv, pt)
	if err != nil {
		t.Fatalf("CBCEncrypt: %v", err)
	}
	assertHex(t, "CBCEncrypt", ct, want)

	back, err := CBCDecrypt(KeyV6, VariantV6, iv, ct)
	if err != nil {
		t.Fatalf("CBCDecrypt: %v", err)
	}
	if !bytes.Equal(back, pt) {
		t.Errorf("round-trip mismatch: got %x", back)
	}
}

// TestDSaltSDerivation covers the v6 response salt trick: the salt is decrypted
// under itself as IV to produce the second half of the HMAC message prefix.
func TestDSaltSDerivation(t *testing.T) {
	salt := mustHex(t, "abcdabcdabcdabcdabcdabcdabcdabcd")

	dsalt, err := CBCDecrypt(KeyV6, VariantV6, salt, salt)
	if err != nil {
		t.Fatalf("CBCDecrypt: %v", err)
	}
	assertHex(t, "DSaltS", dsalt, "dfe2fd175deef4baaf5b3744e2e56dbd")
}

func TestPKCS7(t *testing.T) {
	for _, size := range []int{0, 1, 15, 16, 17, 31, 32} {
		data := bytes.Repeat([]byte{0xAB}, size)
		padded := PKCS7Pad(data)

		if len(padded)%16 != 0 {
			t.Errorf("size %d: padded to %d, not block-aligned", size, len(padded))
		}
		if len(padded) <= size {
			t.Errorf("size %d: padding must always add at least one byte", size)
		}

		back, err := PKCS7Unpad(padded)
		if err != nil {
			t.Fatalf("size %d: PKCS7Unpad: %v", size, err)
		}
		if !bytes.Equal(back, data) {
			t.Errorf("size %d: round-trip mismatch", size)
		}
	}
}

func TestPKCS7UnpadRejectsGarbage(t *testing.T) {
	cases := map[string][]byte{
		"empty":            {},
		"not aligned":      bytes.Repeat([]byte{1}, 17),
		"zero length byte": append(bytes.Repeat([]byte{0xAB}, 15), 0x00),
		"length too big":   append(bytes.Repeat([]byte{0xAB}, 15), 0x11),
		"inconsistent":     append(bytes.Repeat([]byte{0xAB}, 14), 0x02, 0x03),
	}

	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := PKCS7Unpad(in); err == nil {
				t.Error("expected an error, got nil")
			}
		})
	}
}

func TestNewRijndaelRejectsBadKeySize(t *testing.T) {
	for _, size := range []int{0, 1, 15, 17, 19, 21, 33} {
		if _, err := NewRijndael(make([]byte, size), VariantStandard); err == nil {
			t.Errorf("key size %d: expected an error, got nil", size)
		}
	}
}
