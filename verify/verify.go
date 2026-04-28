package verify

import (
	"fmt"
	"net"

	"github.com/miekg/dns"
)

const defaultDNSPort string = "53"

func Verify(acmRecordName string, customResolver string) (cname *dns.CNAME, resolver string, err error) {
	// Default resolver value
	var resolverAddress string = "1.1.1.1"

	// Change resolver if provided
	if customResolver != "" {
		resolverAddress = customResolver
	}

	// Create DNS Client
	client := dns.Client{}

	msg := &dns.Msg{}
	msg.SetQuestion(dns.Fqdn(acmRecordName), dns.TypeCNAME)

	response, _, err := client.Exchange(msg, net.JoinHostPort(resolverAddress, defaultDNSPort))

	if err != nil {
		return nil, resolverAddress, fmt.Errorf("DNS Query Failed: %w", err)
	}

	for _, rr := range response.Answer {
		if cname, ok := rr.(*dns.CNAME); ok {
			return cname, resolverAddress, err
		}

	}
	return nil, resolverAddress, fmt.Errorf("CNAME Record was not found \nCNAME Record Provided: %s", acmRecordName)

}
