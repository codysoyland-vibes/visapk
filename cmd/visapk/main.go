package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/codysoyland-vibes/visapk/internal/ui"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: visapk <repo-url-or-path>\n")
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  visapk https://dl-cdn.alpinelinux.org/alpine/edge/main/x86_64\n")
		fmt.Fprintf(os.Stderr, "  visapk ./my-local-repo\n")
		os.Exit(1)
	}

	repoSource := os.Args[1]
	model := ui.NewModel(repoSource)

	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
