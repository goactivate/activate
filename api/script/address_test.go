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

package script

import "testing"

// The address the script says it points a machine at is written as the pages
// write it: with the port only when a machine has to be told it.
func TestAddress(t *testing.T) {
	for _, tc := range []struct {
		name string
		host string
		port int
		want string
	}{
		{name: "a name on 1688", host: "kms.lan", port: 1688, want: "kms.lan"},
		{name: "an IPv4 address on 1688", host: "10.0.0.5", port: 1688, want: "10.0.0.5"},
		{name: "another port", host: "kms.lan", port: 1689, want: "kms.lan:1689"},
		{name: "an IPv6 address on 1688", host: "fd00::5", port: 1688, want: "[fd00::5]:1688"},
		{name: "an IPv6 address on another port", host: "fd00::5", port: 1689, want: "[fd00::5]:1689"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := address(tc.host, tc.port); got != tc.want {
				t.Errorf("address(%q, %d) = %q, want %q", tc.host, tc.port, got, tc.want)
			}
		})
	}
}
