package dig

import (
	"fmt"
	"strings"

	"github.com/likexian/whois"
	whoisparser "github.com/likexian/whois-parser"
)

type WhoIsField struct {
	Label string
	Value string
}

func WhoIs(domain string) ([]WhoIsField, error) {
	rawResult, err := whois.Whois(domain)

	if err != nil {
		return nil, err
	}

	whoIsResult, err := whoisparser.Parse(rawResult)

	if err != nil {
		return nil, err
	}

	fields := []WhoIsField{
		{"Domain Name", whoIsResult.Domain.Domain},
		{"Registry Domain ID", whoIsResult.Domain.ID},
		{"Registrar WHOIS Server", whoIsResult.Domain.WhoisServer},
		{"Registry Domain URL", whoIsResult.Registrar.ReferralURL},
		{"Updated Date", whoIsResult.Domain.UpdatedDate},
		{"Creation Date", whoIsResult.Domain.CreatedDate},
		{"Expiration Date", whoIsResult.Domain.ExpirationDate},
		{"Registrar Name", whoIsResult.Registrar.Name},
		{"Registrar IANA ID", whoIsResult.Registrar.ID},
		{"Registrar Abuse Contact Email", whoIsResult.Registrar.Email},
		{"Registrar Abuse Contact Phone", whoIsResult.Registrar.Phone},
		{"Status", strings.Join(whoIsResult.Domain.Status, ", ")},
		{"Name Servers", strings.Join(whoIsResult.Domain.NameServers, ", ")},
		{"DNSSEC", fmt.Sprintf("%t", whoIsResult.Domain.DNSSec)},
		{"Registrant Name", whoIsResult.Registrant.Name},
		{"Registrant Organization", whoIsResult.Registrant.Organization},
		{"Registrant ID", whoIsResult.Registrant.ID},
	}

	return fields, nil
}
