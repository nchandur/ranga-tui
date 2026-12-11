package choicelist

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"ranga-tui/internal/tui/theme"
)

type Model struct {
	Items  []string
	Cursor int
}

func New(items ...string) Model { return Model{Items: items} }

func (m *Model) Update(k tea.KeyMsg) (chosen bool) {
	switch k.String() {
	case "up", "k":
		if m.Cursor > 0 {
			m.Cursor--
		}
	case "down", "j":
		if m.Cursor < len(m.Items)-1 {
			m.Cursor++
		}
	case "enter":
		return true
	}
	return false
}

func (m Model) View() string {
	var b strings.Builder
	for i, it := range m.Items {
		if i == m.Cursor {
			b.WriteString(theme.Selected.Render("› " + it))
		} else {
			b.WriteString(theme.Normal.Render("  " + it))
		}
		b.WriteByte('\n')
	}
	return strings.TrimRight(b.String(), "\n")
}
