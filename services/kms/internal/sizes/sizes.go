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

// Package sizes converts lengths and counts to the fixed-width fields the KMS
// protocol writes them in.
//
// Every length in a KMS exchange is a few hundred bytes, far inside any of
// these fields, and a request over 16 KB is refused before it is read. The
// conversions are checked all the same, so that a value that did not fit is
// written as the field's largest value, which a client refuses, rather than
// wrapping round to a small number that reads as a different, well-formed one.
package sizes

import "math"

// U8 is n in a byte.
func U8(n int) uint8 {
	switch {
	case n < 0:
		return 0
	case n > math.MaxUint8:
		return math.MaxUint8
	default:
		return uint8(n)
	}
}

// U16 is n in 16 bits.
func U16(n int) uint16 {
	switch {
	case n < 0:
		return 0
	case n > math.MaxUint16:
		return math.MaxUint16
	default:
		return uint16(n)
	}
}

// U32 is n in 32 bits.
func U32(n int) uint32 {
	switch {
	case n < 0:
		return 0
	case uint64(n) > math.MaxUint32:
		return math.MaxUint32
	default:
		return uint32(n)
	}
}

// I64 is an unsigned 64-bit value as a signed one.
func I64(n uint64) int64 {
	if n > math.MaxInt64 {
		return math.MaxInt64
	}
	return int64(n)
}

// U64 is a signed 64-bit value as an unsigned one.
func U64(n int64) uint64 {
	if n < 0 {
		return 0
	}
	return uint64(n)
}
