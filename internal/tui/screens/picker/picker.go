package picker

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"ranga-tui/internal/engine"
	"ranga-tui/internal/tui/msg"
	"ranga-tui/internal/tui/theme"
)

type Model struct {
	engines       []engine.Info
	cursor        int
	white         bool
	width, height int
}

func New(engines []engine.Info) *Model { return &Model{engines: engines, white: true} }

func (m *Model) Init() tea.Cmd { return nil }

func (m *Model) Update(in tea.Msg) (tea.Model, tea.Cmd) {
	switch v := in.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = v.Width, v.Height
	case tea.KeyMsg:
		switch v.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.engines)-1 {
				m.cursor++
			}
		case "c":
			m.white = !m.white
		case "esc":
			return m, msg.Navigate(msg.ScreenMenu)
		case "enter":
			if len(m.engines) == 0 {
				return m, nil
			}
			id := m.engines[m.cursor].ID
			return m, func() tea.Msg { return msg.StartGameMsg{EngineID: id, PlayerIsWhite: m.white} }
		}
	}
	return m, nil
}

func (m *Model) View() string {
	body := theme.Title.Render("Choose your opponent") + "\n\n"
	for i, e := range m.engines {
		line := fmt.Sprintf("%-14s %4d", e.Name, e.Elo)
		if i == m.cursor {
			body += theme.Selected.Render("› "+line) + "\n"
		} else {
			body += "  " + line + "\n"
		}
	}
	if len(m.engines) > 0 {
		body += "\n" + theme.Dim.Render(m.engines[m.cursor].Blurb) + "\n"
	}
	color := "White"
	if !m.white {
		color = "Black"
	}
	body += "\nPlaying as: " + theme.Selected.Render(color) + "\n\n" +
		theme.Help.Render("↑/↓ move • c switch color • enter start • esc back")
	return theme.Center(m.width, m.height, body)
}
