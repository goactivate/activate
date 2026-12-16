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

// Package connect answers what the Connect page asks of the network: whether
// the DNS record that lets machines find Activate on their own is there, and
// whether it leads to Activate.
package connect

import (
	"context"
	"errors"
	"net"
	"strings"
	"time"
)

// Resolver is the part of net.Resolver the check uses, so the tests can answer
// for the network.
type Resolver interface {
	LookupSRV(ctx context.Context, service, proto, name string) (string, []*net.SRV, error)
}

// lookupTimeout bounds the lookup. A DNS server that does not answer within it
// is not going to, and the page is waiting.
const lookupTimeout = 5 * time.Second

// Record is one target the record names.
type Record struct {
	Target   string
	Port     uint16
	Priority uint16
	Weight   uint16
	// Activate is true when the target is the address and port machines are
	// told to reach Activate on.
	Activate bool
}

// DNSCheck is what a look at the record found.
type DNSCheck struct {
	// Name is the record looked up: _vlmcs._tcp. and the domain.
	Name    string
	Records []Record
	// Problem says why the lookup could not say whether there is a record:
	// the DNS server did not answer, or refused. Empty when it answered,
	// with records or without.
	Problem   string
	CheckedAt time.Time
}

// Found is true when the record exists.
func (c DNSCheck) Found() bool { return len(c.Records) > 0 }

// Service looks the record up.
type Service struct {
	resolver Resolver
	now      func() time.Time
}

// New returns the service, asking resolver; nil asks the system's.
func New(resolver Resolver) *Service {
	if resolver == nil {
		resolver = net.DefaultResolver
	}
	return &Service{resolver: resolver, now: time.Now}
}

// CheckDNS looks up _vlmcs._tcp in domain, the record Windows and Office look
// for when no KMS host is set on them, and marks each target that is address
// on port. An empty domain is not looked up.
func (s *Service) CheckDNS(ctx context.Context, domain, address string, port int) DNSCheck {
	domain = strings.Trim(strings.TrimSpace(domain), ".")
	check := DNSCheck{CheckedAt: s.now()}
	if domain == "" {
		return check
	}
	check.Name = "_vlmcs._tcp." + domain

	ctx, cancel := context.WithTimeout(ctx, lookupTimeout)
	defer cancel()
	_, records, err := s.resolver.LookupSRV(ctx, "vlmcs", "tcp", domain)
	if err != nil {
		var dnsErr *net.DNSError
		if errors.As(err, &dnsErr) && dnsErr.IsNotFound {
			return check
		}
		check.Problem = "The lookup failed: " + err.Error()
		return check
	}

	for _, r := range records {
		target := strings.TrimSuffix(r.Target, ".")
		check.Records = append(check.Records, Record{
			Target:   target,
			Port:     r.Port,
			Priority: r.Priority,
			Weight:   r.Weight,
			Activate: address != "" && strings.EqualFold(target, strings.TrimSuffix(address, ".")) && int(r.Port) == port,
		})
	}
	return check
}
