package shared

import "github.com/charmbracelet/lipgloss"

var (
	ChatStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			Padding(1)

	EditorStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			Padding(1)

	TermStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			Padding(1)

	StatusStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			Padding(1)

	ErrorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("9"))
)
