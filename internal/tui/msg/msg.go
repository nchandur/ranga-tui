package msg

import tea "github.com/charmbracelet/bubbletea"

type ScreenID int

const (
	ScreenMenu ScreenID = iota
	ScreenPicker
	ScreenPlay
	ScreenGameOver
	ScreenAnalysis
)

// ---- Navigation ----

type NavigateMsg struct{ To ScreenID }

func Navigate(to ScreenID) tea.Cmd {
	return func() tea.Msg { return NavigateMsg{To: to} }
}

// emitted by the picker
type StartGameMsg struct {
	EngineID      string
	PlayerIsWhite bool
}

type RematchMsg struct{}

// ---- Placeholders for later phases ----

// UCI process started
type EngineReadyMsg struct {
	GameID int
	Err    error
}

// the engine answered
type BotMoveMsg struct {
	GameID int
	Move   string
	Err    error
}

// one move has been evaluated.
type AnalysisProgressMsg struct {
	Ply      int
	ScoreCP  int
	Class    string
	BestMove string
}

type AnalysisDoneMsg struct {
	Err error
}
