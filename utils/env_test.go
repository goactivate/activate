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

package utils_test

import (
	"testing"
	"time"

	"github.com/goactivate/activate/utils"
)

func TestGetEnv(t *testing.T) {
	tests := []struct {
		name string
		set  bool
		val  string
		def  string
		want string
	}{
		{name: "unset returns default", set: false, def: "fallback", want: "fallback"},
		{name: "set returns value", set: true, val: "actual", def: "fallback", want: "actual"},
		// The case this helper exists for: an orchestrator materialising every
		// declared variable turns an unfilled field into "", and honouring that
		// literally would override the default with nothing.
		{name: "empty is treated as unset", set: true, val: "", def: "fallback", want: "fallback"},
		{name: "whitespace is a real value", set: true, val: " ", def: "fallback", want: " "},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			const key = "ACTIVATE_TEST_STRING"
			if tc.set {
				t.Setenv(key, tc.val)
			}
			if got := utils.GetEnv(key, tc.def); got != tc.want {
				t.Errorf("GetEnv() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestGetEnvAsInt(t *testing.T) {
	tests := []struct {
		name string
		val  string
		def  int
		want int
	}{
		{name: "parses", val: "42", def: 7, want: 42},
		{name: "negative", val: "-3", def: 7, want: -3},
		{name: "zero is not empty", val: "0", def: 7, want: 0},
		{name: "unparseable falls back", val: "many", def: 7, want: 7},
		{name: "empty falls back", val: "", def: 7, want: 7},
		{name: "float falls back", val: "1.5", def: 7, want: 7},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ACTIVATE_TEST_INT", tc.val)
			if got := utils.GetEnvAsInt("ACTIVATE_TEST_INT", tc.def); got != tc.want {
				t.Errorf("GetEnvAsInt() = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestGetEnvAsFloat(t *testing.T) {
	t.Setenv("ACTIVATE_TEST_FLOAT", "0.25")
	if got := utils.GetEnvAsFloat("ACTIVATE_TEST_FLOAT", 1); got != 0.25 {
		t.Errorf("GetEnvAsFloat() = %v, want 0.25", got)
	}
	t.Setenv("ACTIVATE_TEST_FLOAT", "nope")
	if got := utils.GetEnvAsFloat("ACTIVATE_TEST_FLOAT", 1); got != 1 {
		t.Errorf("GetEnvAsFloat() = %v, want the default 1", got)
	}
}

func TestGetEnvAsBool(t *testing.T) {
	tests := []struct {
		val  string
		want bool
	}{
		{"true", true}, {"TRUE", true}, {"True", true}, {"1", true}, {"t", true},
		{"yes", true}, {"Y", true}, {"on", true},
		{"false", false}, {"0", false}, {"f", false},
		{"no", false}, {"n", false}, {"off", false},
		{" yes ", true}, // trimmed
	}

	for _, tc := range tests {
		t.Run(tc.val, func(t *testing.T) {
			t.Setenv("ACTIVATE_TEST_BOOL", tc.val)
			if got := utils.GetEnvAsBool("ACTIVATE_TEST_BOOL", !tc.want); got != tc.want {
				t.Errorf("GetEnvAsBool(%q) = %v, want %v", tc.val, got, tc.want)
			}
		})
	}

	t.Run("unparseable falls back", func(t *testing.T) {
		t.Setenv("ACTIVATE_TEST_BOOL", "maybe")
		if !utils.GetEnvAsBool("ACTIVATE_TEST_BOOL", true) {
			t.Error("GetEnvAsBool() should have returned the default")
		}
	})
}

func TestGetEnvAsDuration(t *testing.T) {
	t.Setenv("ACTIVATE_TEST_DUR", "1m30s")
	if got := utils.GetEnvAsDuration("ACTIVATE_TEST_DUR", time.Second); got != 90*time.Second {
		t.Errorf("GetEnvAsDuration() = %v, want 90s", got)
	}

	// A bare number is the most common way to get this wrong, and it must not
	// be silently read as nanoseconds.
	t.Setenv("ACTIVATE_TEST_DUR", "30")
	if got := utils.GetEnvAsDuration("ACTIVATE_TEST_DUR", time.Second); got != time.Second {
		t.Errorf("GetEnvAsDuration(\"30\") = %v, want the default", got)
	}
}

func TestGetEnvAsSlice(t *testing.T) {
	tests := []struct {
		name string
		val  string
		def  []string
		want []string
	}{
		{name: "splits and trims", val: "a, b ,c", want: []string{"a", "b", "c"}},
		{name: "single value", val: "only", want: []string{"only"}},
		// A trailing comma is how these are most often written by hand, and an
		// empty element in a list of proxies or name servers is never meant.
		{name: "drops empty elements", val: "a,,b,", want: []string{"a", "b"}},
		{name: "all empty falls back", val: ",,,", def: []string{"d"}, want: []string{"d"}},
		{name: "unset falls back", val: "", def: []string{"d"}, want: []string{"d"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ACTIVATE_TEST_SLICE", tc.val)
			got := utils.GetEnvAsSlice("ACTIVATE_TEST_SLICE", tc.def)
			if len(got) != len(tc.want) {
				t.Fatalf("GetEnvAsSlice() = %q, want %q", got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("GetEnvAsSlice() = %q, want %q", got, tc.want)
				}
			}
		})
	}
}
