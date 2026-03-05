package ui

import (
	"fmt"
	"strings"

	"github.com/codysoyland-vibes/visapk/internal/apk"
)

// PackagesModel manages the package list (column 1).
type PackagesModel struct {
	packages  []apk.Package
	filtered  []apk.Package
	cursor    int
	offset    int
	height    int
	width     int
	filter    string
	searching bool
}

func NewPackagesModel() PackagesModel {
	return PackagesModel{}
}

func (m *PackagesModel) SetPackages(pkgs []apk.Package) {
	m.packages = pkgs
	m.applyFilter()
}

func (m *PackagesModel) SetSize(width, height int) {
	m.width = width
	m.height = height - 2 // reserve 2 lines for blank separator + status at bottom
}

func (m *PackagesModel) MoveUp() {
	if m.cursor > 0 {
		m.cursor--
		if m.cursor < m.offset {
			m.offset = m.cursor
		}
	}
}

func (m *PackagesModel) MoveDown() {
	if m.cursor < len(m.filtered)-1 {
		m.cursor++
		if m.cursor >= m.offset+m.height {
			m.offset = m.cursor - m.height + 1
		}
	}
}

func (m *PackagesModel) PageUp() {
	m.cursor -= m.height
	if m.cursor < 0 {
		m.cursor = 0
	}
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
}

func (m *PackagesModel) PageDown() {
	last := len(m.filtered) - 1
	m.cursor += m.height
	if m.cursor > last {
		m.cursor = last
	}
	if m.cursor >= m.offset+m.height {
		m.offset = m.cursor - m.height + 1
	}
}

func (m *PackagesModel) StartSearch() {
	m.searching = true
	m.cursor = 0
	m.offset = 0
}

func (m *PackagesModel) StopSearch() {
	m.searching = false
	m.filter = ""
	m.applyFilter()
}

func (m *PackagesModel) SearchAppend(r rune) {
	m.filter += string(r)
	m.applyFilter()
	m.cursor = 0
	m.offset = 0
}

func (m *PackagesModel) SearchBackspace() {
	runes := []rune(m.filter)
	if len(runes) > 0 {
		m.filter = string(runes[:len(runes)-1])
		m.applyFilter()
		m.cursor = 0
		m.offset = 0
	}
}

func (m *PackagesModel) Selected() *apk.Package {
	if len(m.filtered) == 0 {
		return nil
	}
	return &m.filtered[m.cursor]
}

func (m *PackagesModel) applyFilter() {
	if m.filter == "" {
		m.filtered = m.packages
		return
	}
	m.filtered = nil
	for _, pkg := range m.packages {
		if strings.Contains(pkg.Name, m.filter) {
			m.filtered = append(m.filtered, pkg)
		}
	}
	if m.cursor >= len(m.filtered) {
		m.cursor = max(0, len(m.filtered)-1)
	}
}

func (m *PackagesModel) View(active bool) string {
	if len(m.filtered) == 0 && !m.searching {
		return "No packages"
	}

	var b strings.Builder

	listHeight := m.height
	if m.searching {
		bar := selectedStyle.Render("/ ") + normalStyle.Render(m.filter) + selectedStyle.Render("█")
		b.WriteString(bar + "\n")
		listHeight = m.height - 1
	}

	end := m.offset + listHeight
	if end > len(m.filtered) {
		end = len(m.filtered)
	}

	if len(m.filtered) == 0 {
		b.WriteString(normalStyle.Render("  No matches"))
	} else {
		for i := m.offset; i < end; i++ {
			pkg := m.filtered[i]
			line := truncate(pkg.APKFile, m.width)

			if i == m.cursor && active {
				b.WriteString(selectedStyle.Render("▸ " + line))
			} else if i == m.cursor {
				b.WriteString(normalStyle.Bold(true).Render("▸ " + line))
			} else {
				b.WriteString(normalStyle.Render("  " + line))
			}

			if i < end-1 {
				b.WriteString("\n")
			}
		}
	}

	// Status line.
	status := fmt.Sprintf(" %d/%d", m.cursor+1, len(m.filtered))
	b.WriteString("\n")
	b.WriteString(statusStyle.Render(status))

	return b.String()
}

func truncate(s string, maxLen int) string {
	if maxLen <= 0 {
		return s
	}
	maxLen -= 2 // Account for cursor prefix.
	if maxLen < 0 {
		maxLen = 0
	}
	if len(s) > maxLen {
		if maxLen > 3 {
			return s[:maxLen-3] + "..."
		}
		return s[:maxLen]
	}
	return s
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
