package ui

import "github.com/charmbracelet/lipgloss"

var (
	// Column border styles.
	columnStyle = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color("#45475A"))

	activeColumnStyle = lipgloss.NewStyle().
				Border(lipgloss.NormalBorder()).
				BorderForeground(lipgloss.Color("#89B4FA"))

	// Title styles.
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#CBA6F7")).
			Padding(0, 1)

	// Command bar styles.
	commandBarStyle = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color("#45475A")).
			Padding(0, 1)

	activeCommandBarStyle = lipgloss.NewStyle().
				Border(lipgloss.NormalBorder()).
				BorderForeground(lipgloss.Color("#89B4FA")).
				Padding(0, 1)

	commandLabelStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#6C7086"))

	commandValueStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#CDD6F4"))

	// Selection styles.
	selectedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#89B4FA")).
			Bold(true)

	normalStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#CDD6F4"))

	// Status bar.
	statusStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#6C7086")).
			Padding(0, 1)

	// Header / repo line.
	repoStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#6C7086")).
			Padding(0, 1)

	// Directory entries in the file list.
	dirStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#89DCEB")).
			Bold(true)

	// File size annotation in the file list.
	sizeStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#A6E3A1"))
)
