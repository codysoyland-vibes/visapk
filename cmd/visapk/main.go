package main

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/codysoyland-vibes/visapk/internal/ui"
)

const helpText = `visapk - browse Alpine Linux APK repositories

Usage:
  visapk <repo-url-or-path>

Arguments:
  repo-url-or-path  URL or local path to an APK repository index

Examples:
  visapk https://dl-cdn.alpinelinux.org/alpine/edge/main/x86_64
  visapk https://dl-cdn.alpinelinux.org/alpine/v3.21/main/x86_64
  visapk ./my-local-repo

Navigation:
  j/k or ↑/↓   Move up/down
  Enter/→       Focus next column
  Esc/←         Focus previous column
  /             Search/filter
  q             Quit`

func printHelp(w *os.File) {
	fmt.Fprintln(w, helpText)
}

func isValidSource(source string) (bool, string) {
	if strings.HasPrefix(source, "http://") || strings.HasPrefix(source, "https://") {
		return true, ""
	}
	if _, err := os.Stat(source); err == nil {
		return true, ""
	}
	return false, fmt.Sprintf("not a valid URL or existing path: %q", source)
}

func main() {
	if len(os.Args) < 2 {
		printHelp(os.Stderr)
		os.Exit(1)
	}

	arg := os.Args[1]
	if arg == "-h" || arg == "--help" {
		printHelp(os.Stdout)
		os.Exit(0)
	}

	if ok, reason := isValidSource(arg); !ok {
		fmt.Fprintf(os.Stderr, "Error: %s\n\n", reason)
		printHelp(os.Stderr)
		os.Exit(1)
	}

	model := ui.NewModel(arg)

	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
