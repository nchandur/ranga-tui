package theme

import "github.com/charmbracelet/lipgloss"

var (
	Title    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212"))
	Selected = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86"))
	Normal   = lipgloss.NewStyle()
	Dim      = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	Help     = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	Error    = lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
)

func Center(w, h int, content string) string {
	if w == 0 || h == 0 {
		return content
	}
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, content)
}
