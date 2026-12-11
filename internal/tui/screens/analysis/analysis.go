package analysis

import (
	tea "github.com/charmbracelet/bubbletea"

	"ranga-tui/internal/tui/msg"
	"ranga-tui/internal/tui/theme"
)

type Model struct {
	width, height int
	done          bool
}

func New() *Model { return &Model{} }

func (m *Model) Init() tea.Cmd { return nil } // TODO: start analyzer cmd

func (m *Model) Update(in tea.Msg) (tea.Model, tea.Cmd) {
	switch v := in.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = v.Width, v.Height
	case msg.AnalysisProgressMsg:
		// TODO: append evaluation for v.Ply
	case msg.AnalysisDoneMsg:
		m.done = true
	case tea.KeyMsg:
		if v.String() == "esc" {
			return m, msg.Navigate(msg.ScreenMenu)
		}
	}
	return m, nil
}

func (m *Model) View() string {
	body := theme.Title.Render("Analysis") + "\n\n" +
		theme.Dim.Render("[ replay board + eval + move quality go here ]") + "\n\n" +
		theme.Help.Render("esc menu")
	return theme.Center(m.width, m.height, body)
}
