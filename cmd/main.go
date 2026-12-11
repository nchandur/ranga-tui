package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"ranga-tui/internal/engine"
	"ranga-tui/internal/tui"
)

func main() {
	app := tui.New(engine.Catalog())
	if _, err := tea.NewProgram(app, tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
