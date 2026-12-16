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

// A name goes between single quotes in the script, and PowerShell takes the
// typographic single quotes for quotes too.
func TestQuoted(t *testing.T) {
	got := quoted.Replace("Joe's \u2018Office\u2019 \u201aold\u201b")
	if want := "Joe''s ''Office'' ''old''"; got != want {
		t.Errorf("quoted = %q, want %q", got, want)
	}
}
