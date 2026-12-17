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

package connect_test

import (
	"context"
	"errors"
	"net"
	"testing"

	"github.com/goactivate/activate/services/connect"
)

// answers is a resolver with fixed answers for one name.
type answers struct {
	name    string
	records []*net.SRV
	err     error
	asked   int
}

func (a *answers) LookupSRV(_ context.Context, service, proto, name string) (string, []*net.SRV, error) {
	a.asked++
	if service != "vlmcs" || proto != "tcp" || name != a.name {
		return "", nil, &net.DNSError{Err: "no such host", Name: name, IsNotFound: true}
	}
	return "_vlmcs._tcp." + name + ".", a.records, a.err
}

func TestCheckDNS(t *testing.T) {
	tests := []struct {
		name     string
		resolver *answers
		domain   string
		found    bool
		activate []bool
		problem  bool
	}{
		{
			name:     "the record leads to Activate",
			resolver: &answers{name: "corp.lan", records: []*net.SRV{{Target: "KMS.corp.lan.", Port: 1688}}},
			domain:   "corp.lan.",
			found:    true,
			activate: []bool{true},
		},
		{
			name: "another host in the record is marked as not Activate",
			resolver: &answers{name: "corp.lan", records: []*net.SRV{
				{Target: "kms.corp.lan.", Port: 1688},
				{Target: "old-kms.corp.lan.", Port: 1688},
				{Target: "kms.corp.lan.", Port: 1689},
			}},
			domain:   "corp.lan",
			found:    true,
			activate: []bool{true, false, false},
		},
		{
			name:     "no record",
			resolver: &answers{name: "elsewhere.lan"},
			domain:   "corp.lan",
		},
		{
			name:     "a DNS server that does not answer",
			resolver: &answers{name: "corp.lan", err: errors.New("i/o timeout")},
			domain:   "corp.lan",
			problem:  true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			check := connect.New(tt.resolver).CheckDNS(context.Background(), tt.domain, "kms.corp.lan", 1688)
			if check.Name != "_vlmcs._tcp.corp.lan" {
				t.Errorf("name = %q", check.Name)
			}
			if check.Found() != tt.found || (check.Problem != "") != tt.problem {
				t.Fatalf("found = %v, problem = %q", check.Found(), check.Problem)
			}
			for i, want := range tt.activate {
				if check.Records[i].Activate != want {
					t.Errorf("record %d (%s:%d) Activate = %v", i, check.Records[i].Target, check.Records[i].Port, check.Records[i].Activate)
				}
			}
			if check.CheckedAt.IsZero() {
				t.Error("the check has no time")
			}
		})
	}
}

func TestNoDomainIsNotLookedUp(t *testing.T) {
	r := &answers{name: "corp.lan"}
	check := connect.New(r).CheckDNS(context.Background(), " ", "kms.corp.lan", 1688)
	if r.asked != 0 || check.Name != "" || check.Found() {
		t.Errorf("asked %d times, check = %+v", r.asked, check)
	}
}
