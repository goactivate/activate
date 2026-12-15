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

// Package wire encodes and decodes the KMS request and response bodies that
// travel inside the RPC stubs: the fields, their byte order, and the UTF-16
// machine name and ePID.
package wire

import (
	"time"

	"github.com/goactivate/activate/services/kms/internal/sizes"
)

// Windows FILETIME counts 100-nanosecond ticks since 1601-01-01 UTC.
const (
	ticksPerSecond   = 10_000_000
	nanosPerTick     = 100
	epochDifference  = 11644473600 // seconds between 1601-01-01 and 1970-01-01
	filetimeUnixBase = epochDifference * ticksPerSecond
)

// FiletimeToTime converts a Windows FILETIME to a Go time in UTC.
func FiletimeToTime(ft uint64) time.Time {
	if ft < filetimeUnixBase {
		// Pre-1970 timestamps are meaningless here and usually indicate a
		// malformed request; clamp rather than produce a wild date.
		return time.Unix(0, 0).UTC()
	}

	ticks := ft - filetimeUnixBase
	return time.Unix(sizes.I64(ticks/ticksPerSecond), sizes.I64(ticks%ticksPerSecond)*nanosPerTick).UTC()
}

// TimeToFiletime converts a Go time to a Windows FILETIME.
func TimeToFiletime(t time.Time) uint64 {
	u := t.UTC()
	if u.Unix() < 0 {
		return 0
	}

	return sizes.U64(u.Unix())*ticksPerSecond + sizes.U64(int64(u.Nanosecond()))/nanosPerTick + filetimeUnixBase
}
