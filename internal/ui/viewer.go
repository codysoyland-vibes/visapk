package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
)

// ViewerModel manages the file content viewer (column 3).
type ViewerModel struct {
	viewport viewport.Model
	content  string
	ready    bool
	width    int
	height   int
}

func NewViewerModel() ViewerModel {
	return ViewerModel{}
}

func (m *ViewerModel) SetSize(width, height int) {
	m.width = width
	m.height = height
	if m.ready {
		m.viewport.Width = width
		m.viewport.Height = height - 2 // reserve 2 lines for \n + scroll indicator
	}
}

func (m *ViewerModel) SetContent(content string) {
	m.content = content
	if !m.ready {
		m.viewport = viewport.New(m.width, m.height-2)
		m.ready = true
	}
	m.viewport.SetContent(content)
	m.viewport.GotoTop()
}

func (m *ViewerModel) ScrollUp() {
	if m.ready {
		m.viewport.LineUp(1)
	}
}

func (m *ViewerModel) ScrollDown() {
	if m.ready {
		m.viewport.LineDown(1)
	}
}

func (m *ViewerModel) PageUp() {
	if m.ready {
		m.viewport.HalfViewUp()
	}
}

func (m *ViewerModel) PageDown() {
	if m.ready {
		m.viewport.HalfViewDown()
	}
}

func (m *ViewerModel) View() string {
	if !m.ready || m.content == "" {
		return "No content"
	}

	view := m.viewport.View()

	// Add scroll indicator.
	percent := m.viewport.ScrollPercent()
	var indicator string
	if percent <= 0 {
		indicator = "top"
	} else if percent >= 1.0 {
		indicator = "end"
	} else {
		indicator = strings.Repeat("·", int(percent*10)) + strings.Repeat(" ", 10-int(percent*10))
	}

	return view + "\n" + statusStyle.Render(indicator)
}
