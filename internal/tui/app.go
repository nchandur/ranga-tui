package tui

import (
	tea "github.com/charmbracelet/bubbletea"

	"ranga-tui/internal/engine"
	"ranga-tui/internal/tui/msg"
	"ranga-tui/internal/tui/screens/analysis"
	"ranga-tui/internal/tui/screens/gameover"
	"ranga-tui/internal/tui/screens/menu"
	"ranga-tui/internal/tui/screens/picker"
	"ranga-tui/internal/tui/screens/play"
)

type App struct {
	catalog       []engine.Info
	current       tea.Model
	last          msg.StartGameMsg // remembered for rematches
	width, height int
}

func New(catalog []engine.Info) *App {
	a := &App{catalog: catalog}
	a.current = menu.New()
	return a
}

func (a *App) Init() tea.Cmd { return a.current.Init() }

func (a *App) Update(in tea.Msg) (tea.Model, tea.Cmd) {
	switch v := in.(type) {
	case tea.WindowSizeMsg:
		a.width, a.height = v.Width, v.Height
	case tea.KeyMsg:
		if v.String() == "ctrl+c" {
			// TODO(engine phase): close any running engine before quitting.
			return a, tea.Quit
		}
	case msg.NavigateMsg:
		return a, a.goTo(v.To)
	case msg.StartGameMsg:
		a.last = v
		return a, a.goTo(msg.ScreenPlay)
	case msg.RematchMsg:
		return a, a.goTo(msg.ScreenPlay)
	}

	var cmd tea.Cmd
	a.current, cmd = a.current.Update(in)
	return a, cmd
}

func (a *App) View() string { return a.current.View() }

func (a *App) goTo(to msg.ScreenID) tea.Cmd {
	var s tea.Model
	switch to {
	case msg.ScreenMenu:
		s = menu.New()
	case msg.ScreenPicker:
		s = picker.New(a.catalog)
	case msg.ScreenPlay:
		info, ok := engine.ByID(a.last.EngineID)
		if !ok {
			s = menu.New()
			break
		}
		s = play.New(info, a.last.PlayerIsWhite)
	case msg.ScreenGameOver:
		s = gameover.New()
	case msg.ScreenAnalysis:
		s = analysis.New()
	default:
		return nil
	}
	s, _ = s.Update(tea.WindowSizeMsg{Width: a.width, Height: a.height})
	a.current = s
	return s.Init()
}
