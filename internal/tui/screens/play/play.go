package play

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"ranga-tui/internal/engine"
	"ranga-tui/internal/tui/msg"
	"ranga-tui/internal/tui/theme"
)

type Model struct {
	info          engine.Info
	playerWhite   bool
	gameID        int
	width, height int
}

var nextGameID int

func New(info engine.Info, playerWhite bool) *Model {
	nextGameID++
	return &Model{info: info, playerWhite: playerWhite, gameID: nextGameID}
}

func (m *Model) Init() tea.Cmd { return nil }

func (m *Model) Update(in tea.Msg) (tea.Model, tea.Cmd) {
	switch v := in.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = v.Width, v.Height
	case msg.BotMoveMsg:
		if v.GameID != m.gameID {
			return m, nil // stale reply from an earlier game
		}
		// TODO(phase: engine): apply v.Move
	case tea.KeyMsg:
		switch v.String() {
		case "esc":
			return m, msg.Navigate(msg.ScreenMenu)
		case "g": // placeholder: pretend the game ended
			return m, msg.Navigate(msg.ScreenGameOver)
		}
	}
	return m, nil
}

func (m *Model) View() string {
	color := "White"
	if !m.playerWhite {
		color = "Black"
	}
	body := theme.Title.Render(fmt.Sprintf("You (%s) vs %s", color, m.info.Name)) + "\n\n" +
		theme.Dim.Render("[ board goes here ]") + "\n\n" +
		theme.Help.Render("g end game (placeholder) • esc menu")
	return theme.Center(m.width, m.height, body)
}
