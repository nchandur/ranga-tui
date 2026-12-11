package menu

import (
	tea "github.com/charmbracelet/bubbletea"

	"ranga-tui/internal/tui/components/choicelist"
	"ranga-tui/internal/tui/msg"
	"ranga-tui/internal/tui/theme"
)

type Model struct {
	list         choicelist.Model
	width, height int
}

func New() *Model { return &Model{list: choicelist.New("Play vs engine", "Quit")} }

func (m *Model) Init() tea.Cmd { return nil }

func (m *Model) Update(in tea.Msg) (tea.Model, tea.Cmd) {
	switch v := in.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = v.Width, v.Height
	case tea.KeyMsg:
		if m.list.Update(v) {
			switch m.list.Cursor {
			case 0:
				return m, msg.Navigate(msg.ScreenPicker)
			case 1:
				return m, tea.Quit
			}
		}
	}
	return m, nil
}

func (m *Model) View() string {
	body := theme.Title.Render("♞ ranga-tui") + "\n\n" + m.list.View() + "\n\n" +
		theme.Help.Render("↑/↓ move • enter select • ctrl+c quit")
	return theme.Center(m.width, m.height, body)
}
