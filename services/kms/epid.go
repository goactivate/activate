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
	"crypto/rand"
	"fmt"
	"math/big"
	"time"

	"github.com/goactivate/activate/services/productdb"
)

// licenseChannelVolume is part 5 of the ePID: 03 marks a volume (GVLK/MAK)
// channel, which is the only channel a KMS host issues.
const licenseChannelVolume = 3

// GenerateEPID makes up the extended PID of a KMS host that has the given host
// key, in the given language, such as
// "06401-00206-566-174993-03-1033-9600.0000-2802018".
//
// The parts are: the platform of the Windows build the host runs, the host
// key's group, the key's serial (split across two parts), the licence channel,
// the language, the build, and the day of the year (1 January being 000) and the
// year the host was activated. A real host's ePID is all of a piece: its key is
// one that installs on its build, and it was activated after both came out. One
// made up here is too, so nothing in it gives it away.
//
// The host key is one from the product file, which has checked that it lists at
// least one build and serials the parts have room for.
func GenerateEPID(key productdb.HostKey, lcid int) string {
	build := key.Builds[randomIntN(len(key.Builds))]
	serial := key.First + randomIntN(key.Last-key.First+1)

	since := key.Released
	if build.Released.After(since) {
		since = build.Released
	}
	activated := randomDateSince(since)

	return fmt.Sprintf("%05d-%05d-%03d-%06d-%02d-%d-%04d.0000-%03d%04d",
		build.Platform,
		key.Group,
		serial/1000000,
		serial%1000000,
		licenseChannelVolume,
		lcid,
		build.Number,
		activated.YearDay()-1,
		activated.Year(),
	)
}

// randomDateSince picks a moment between since and now, so the host looks like
// it was activated at some plausible point after its key and build came out.
func randomDateSince(since time.Time) time.Time {
	span := int64(time.Now().UTC().Sub(since).Seconds())
	if span <= 0 {
		// A clock set before the key came out: the day it came out is still a
		// date the host could have.
		return since
	}
	return since.Add(time.Duration(randomInt64N(span)) * time.Second)
}

// randomIntN and randomInt64N return a number in [0, n), from crypto/rand.
//
// Nothing about an ePID is secret, but the linter denies math/rand outright, and
// one source of randomness is easier to reason about than two.
func randomIntN(n int) int { return int(randomInt64N(int64(n))) }

func randomInt64N(n int64) int64 {
	if n <= 1 {
		return 0
	}
	v, err := rand.Int(rand.Reader, big.NewInt(n))
	if err != nil {
		// crypto/rand does not fail on any platform Activate runs on; the low end
		// of the range is still a well-formed ePID.
		return 0
	}
	return v.Int64()
}
