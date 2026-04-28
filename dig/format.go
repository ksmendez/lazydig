package dig

import (
	"fmt"
	"math/rand"
	"strings"

	"charm.land/lipgloss/v2"
)

// var terminalWidth, _, _ = term.GetSize(os.Stdout.Fd())

var terminalWidth = 80

func FormatResult(result *Result, whoisFields []WhoIsField) {

	toolHeaderRender(result.Domain, result.Resolver)
	renderRecord(result)
	renderWhoIs(whoisFields)
}

func randNum() int {
	ranNum := rand.Intn(len(palette))
	return ranNum
}

func toolHeaderRender(domain string, resolver string) {

	left := toolNameStyle.Render("lazydig ") + accentStyle.Render(domain)
	right := "[" + "Resolver: " + accentStyle.Render(resolver) + "]"

	gap := terminalWidth - lipgloss.Width(left) - lipgloss.Width(right)

	line := left + strings.Repeat(" ", gap) + right

	fmt.Println(borderStyle.PaddingTop(1).Render(line))
}

func recordHeaderRender(recordName string, recordMeaning string) {
	ranNum := randNum()

	bg := lipgloss.Color(palette[ranNum])
	fg := lipgloss.Lighten(bg, 0.4)

	style := recordHeaderStyle.Background(bg).Foreground(fg)

	recordHeader := fmt.Sprintf("=== %s - %s ===", recordName, recordMeaning)
	fmt.Println(style.Render(recordHeader))
}

func emptyRecordRender(recordName string) {
	emptyRecord := fmt.Sprintf("- %s record is empty -", recordName)
	fmt.Println(emptyRecordStyle.Render(emptyRecord))
}

func renderRecord(result *Result) {
	for _, rt := range SupportedRecords {
		rrs, ok := result.Records[rt.name]
		if !ok {
			recordHeaderRender(rt.name, rt.meaning)
			emptyRecordRender(rt.name)
			continue
		}

		recordHeaderRender(rt.name, rt.meaning)
		for _, rr := range rrs {
			line := accentStyle.Bold(true).Render("> ") + rr.String()
			fmt.Println(recordLineStyle.Render(line))
		}
		fmt.Println()
	}
}

func renderWhoIs(whoisFields []WhoIsField) {
	if whoisFields != nil {

		fmt.Println(recordHeaderStyle.Render("=== WHOIS ==="))

		for _, wif := range whoisFields {

			fmt.Println(accentStyle.Render("> ") + accentStyle.Render(wif.Label) + ": " + wif.Value)

		}
		fmt.Println()
	}

}
