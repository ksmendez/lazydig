package verify

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/miekg/dns"
)

func FormatVerifyResult(acmRecordName string, resolver string, result *dns.CNAME) {
	renderToolName(acmRecordName, resolver)

	divider := dividerStyle.Render(strings.Repeat("─", verifyWidth))

	fmt.Println(verifyHeaderStyle.Render("=== AWS Certificate Manager (ACM) Verification ==="))

	// Valid Record Markup
	fmt.Println(divider)
	fmt.Println(labelStyle.Render("Record Name: ") + acmRecordName)
	fmt.Println(labelStyle.Render("Record Value: ") + result.Target)
	fmt.Println(divider)

	// Valid record
	fmt.Println(passStyle.Render("  √ CNAME record found"))
	fmt.Println()
}

func FormatVerifyError(acmRecordName string, resolver string, err error) {
	renderToolName(acmRecordName, resolver)

	divider := dividerStyle.Render(strings.Repeat("─", verifyWidth))

	fmt.Println(verifyHeaderStyle.Render("=== AWS Certificate Manager (ACM) Verification ==="))
	fmt.Println(divider)

	// Invalid Record Markup
	fmt.Println(labelStyle.Render("Record Name: ") + acmRecordName)
	fmt.Println(divider)

	// Error
	fmt.Println(failStyle.Render("  X " + err.Error()))
	fmt.Println()
}

func renderToolName(acmRecordName string, resolver string) {
	var verifyWidth = 80

	left := toolNameStyle.Render("lazydig ") + accentStyle.Render(acmRecordName)
	right := "[" + "Resolver: " + accentStyle.Render(resolver) + "]"

	gap := verifyWidth - lipgloss.Width(left) - lipgloss.Width(right)

	line := left + strings.Repeat(" ", gap) + right
	fmt.Println(borderStyle.PaddingTop(1).Render(line))
}
