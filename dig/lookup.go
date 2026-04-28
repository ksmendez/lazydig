package dig

import (
	"net"
	"sync"

	"github.com/miekg/dns"
)

type dnsRecordDef struct {
	name    string
	dnsType uint16
	meaning string
}

var SupportedRecords = []dnsRecordDef{
	{name: "A", dnsType: dns.TypeA, meaning: "IPv4 Address"},
	{name: "AAAA", dnsType: dns.TypeAAAA, meaning: "IPv6 Address"},
	{name: "MX", dnsType: dns.TypeMX, meaning: "Mail Exchange"},
	{name: "NS", dnsType: dns.TypeNS, meaning: "Nameserver"},
	{name: "TXT", dnsType: dns.TypeTXT, meaning: "Text Record"},
	{name: "CNAME", dnsType: dns.TypeCNAME, meaning: "Canonical Name"},
	{name: "SOA", dnsType: dns.TypeSOA, meaning: "Start of Authority"},
	{name: "CAA", dnsType: dns.TypeCAA, meaning: "Certificate Authority Authorization"},
}

type Result struct {
	Domain   string
	Resolver string
	Records  map[string][]dns.RR
}

const defaultDNSPort string = "53"

func Lookup(domain string, customResolver string) (*Result, error) {
	// Default resolver value
	var resolverAddress string = "1.1.1.1"

	// Change resolver if provided
	if customResolver != "" {
		resolverAddress = customResolver
	}

	// Create DNS Client
	client := dns.Client{}

	result := &Result{
		Domain:   domain,
		Resolver: resolverAddress,
		Records:  make(map[string][]dns.RR),
	}

	var wg sync.WaitGroup
	var mu sync.Mutex

	// Loop over recordOrder
	for _, rt := range SupportedRecords {
		wg.Add(1)

		go func(rt dnsRecordDef) {
			defer wg.Done()

			// Build DNS query
			msg := &dns.Msg{}
			msg.SetQuestion(dns.Fqdn(domain), rt.dnsType)

			response, _, err := client.Exchange(msg, net.JoinHostPort(resolverAddress, defaultDNSPort))

			if err != nil {
				return
			}

			if len(response.Answer) == 0 {
				return
			}

			mu.Lock()

			for _, rr := range response.Answer {
				result.Records[rt.name] = append(result.Records[rt.name], rr)
			}
			mu.Unlock()
		}(rt)
	}
	wg.Wait()

	return result, nil
}
