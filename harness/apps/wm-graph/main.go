// Command wm-graph shows the TODOs of a wm spec as waves next to the selected TODO and the git graph of its branches.
package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func main() {
	program := tea.NewProgram(newModel(os.Args[1:], markdownStyle()), tea.WithAltScreen(), tea.WithMouseCellMotion())
	if _, err := program.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "wm-graph:", err)
		os.Exit(1)
	}
}

func markdownStyle() string {
	if lipgloss.HasDarkBackground() {
		return "dark"
	}
	return "light"
}
