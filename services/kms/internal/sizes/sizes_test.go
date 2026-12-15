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

package sizes

import (
	"math"
	"testing"
)

func TestConversionsClampInsteadOfWrapping(t *testing.T) {
	cases := []struct {
		name string
		got  uint64
		want uint64
	}{
		{"U8 fits", uint64(U8(200)), 200},
		{"U8 too big", uint64(U8(256)), math.MaxUint8},
		{"U8 negative", uint64(U8(-1)), 0},
		{"U16 fits", uint64(U16(4280)), 4280},
		{"U16 too big", uint64(U16(70000)), math.MaxUint16},
		{"U16 negative", uint64(U16(-5)), 0},
		{"U32 fits", uint64(U32(10080)), 10080},
		{"U32 too big", uint64(U32(math.MaxInt64)), math.MaxUint32},
		{"U32 negative", uint64(U32(-5)), 0},
		{"U64 fits", U64(42), 42},
		{"U64 negative", U64(-42), 0},
	}
	for _, tc := range cases {
		if tc.got != tc.want {
			t.Errorf("%s: got %d, want %d", tc.name, tc.got, tc.want)
		}
	}
	if got := I64(math.MaxUint64); got != math.MaxInt64 {
		t.Errorf("I64(MaxUint64) = %d, want MaxInt64", got)
	}
	if got := I64(7); got != 7 {
		t.Errorf("I64(7) = %d, want 7", got)
	}
}
