package gameover

import (
	tea "github.com/charmbracelet/bubbletea"

	"ranga-tui/internal/tui/components/choicelist"
	"ranga-tui/internal/tui/msg"
	"ranga-tui/internal/tui/theme"
)

type Model struct {
	list          choicelist.Model
	width, height int
}

func New() *Model {
	return &Model{list: choicelist.New("Rematch", "Analyze", "Main menu")}
}

func (m *Model) Init() tea.Cmd { return nil }

func (m *Model) Update(in tea.Msg) (tea.Model, tea.Cmd) {
	switch v := in.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = v.Width, v.Height
	case tea.KeyMsg:
		if m.list.Update(v) {
			switch m.list.Cursor {
			case 0:
				return m, func() tea.Msg { return msg.RematchMsg{} }
			case 1:
				return m, msg.Navigate(msg.ScreenAnalysis)
			case 2:
				return m, msg.Navigate(msg.ScreenMenu)
			}
		}
	}
	return m, nil
}

func (m *Model) View() string {
	body := theme.Title.Render("Game over") + "\n" +
		theme.Dim.Render("Result: (placeholder)") + "\n\n" + m.list.View()
	return theme.Center(m.width, m.height, body)
}
