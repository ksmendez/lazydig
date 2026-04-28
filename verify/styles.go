package verify

import (
	"charm.land/lipgloss/v2"
)

var verifyWidth = 80

var (
	toolNameStyle = lipgloss.NewStyle().
			Bold(true)

	accentStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#B671D5"))

	borderStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder(), false, false, true, false).
			BorderForeground(lipgloss.Color("#CCC"))

	verifyHeaderStyle = lipgloss.NewStyle().Bold(true).Background(lipgloss.Color("#07506c")).Width(verifyWidth)

	labelStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#8671D5"))

	passStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#559471"))

	failStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#942660"))

	dividerStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#ccc"))
)
