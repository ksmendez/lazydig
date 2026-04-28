package dig

import "charm.land/lipgloss/v2"

var palette = []string{
	"#225B1F",
	"#07506C",
	"#A57E06",
	"#942660",
	"#B9B9BA",
	"#A64B08",
	"#21519B",
	"#5D2764",
	"#135D68",
}

var (
	toolNameStyle = lipgloss.NewStyle().
			Bold(true)

	accentStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#B671D5"))

	borderStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder(), false, false, true, false).
			BorderForeground(lipgloss.Color("#CCC"))

	recordHeaderStyle = lipgloss.NewStyle().
				Bold(true).
				Background(lipgloss.Color("#395825")).
				Foreground(lipgloss.Color("#D2F98A")).
				Width(terminalWidth)

	emptyRecordStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#A3A3A7")).
				Width(terminalWidth).
				Padding(1, 2, 1, 2)

	recordLineStyle = lipgloss.NewStyle().
			Width(terminalWidth).
			PaddingLeft(2)

	whoIsStyle = lipgloss.NewStyle().
			Width(terminalWidth).
			Bold(true).
			Padding(1, 2, 1, 2).
			Border(lipgloss.RoundedBorder(), false, false, true, false).
			BorderForeground(lipgloss.Color("#CCC"))
)
