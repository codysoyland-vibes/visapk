package ui

import (
	"fmt"
	"strings"

	"github.com/codysoyland-vibes/visapk/internal/apk"
)

// FilesModel manages the file list (column 2).
type FilesModel struct {
	allFiles   []apk.FileEntry // full flat list from APK
	files      []apk.FileEntry // filtered to current directory
	currentDir string          // e.g. "", "usr/", "usr/bin/"
	cursor     int
	offset     int
	height     int
	width      int
}

func NewFilesModel() FilesModel {
	return FilesModel{}
}

func (m *FilesModel) SetFiles(files []apk.FileEntry) {
	m.allFiles = files
	m.currentDir = ""
	m.filterFiles()
}

// CurrentDir returns the current directory path being browsed.
func (m *FilesModel) CurrentDir() string {
	return m.currentDir
}

// EnterDir navigates into a subdirectory or up to the parent.
func (m *FilesModel) EnterDir(name string) {
	if name == ".." {
		// Go up: "usr/bin/" -> "usr/", "usr/" -> ""
		dir := strings.TrimSuffix(m.currentDir, "/")
		if idx := strings.LastIndex(dir, "/"); idx >= 0 {
			m.currentDir = dir[:idx+1]
		} else {
			m.currentDir = ""
		}
	} else {
		m.currentDir = m.currentDir + name + "/"
	}
	m.filterFiles()
}

func (m *FilesModel) filterFiles() {
	m.cursor = 0
	m.offset = 0
	m.files = m.files[:0]

	// Add ".." entry when inside a subdirectory.
	if m.currentDir != "" {
		m.files = append(m.files, apk.FileEntry{Name: "..", IsDir: true})
	}

	seen := make(map[string]bool)
	for _, f := range m.allFiles {
		if !strings.HasPrefix(f.Name, m.currentDir) {
			continue
		}
		rel := f.Name[len(m.currentDir):]
		if rel == "" {
			continue
		}

		// Check if this is an immediate child or a deeper entry.
		if slashIdx := strings.Index(rel, "/"); slashIdx >= 0 {
			// Deeper entry — synthesize a directory for the first component.
			dirName := rel[:slashIdx]
			if !seen[dirName] {
				seen[dirName] = true
				m.files = append(m.files, apk.FileEntry{Name: dirName, IsDir: true})
			}
		} else {
			// Immediate child file.
			if !seen[rel] {
				seen[rel] = true
				entry := f
				entry.Name = rel
				m.files = append(m.files, entry)
			}
		}
	}
}

func (m *FilesModel) SetSize(width, height int) {
	m.width = width
	m.height = height - 2 // reserve 2 lines for blank separator + status at bottom
}

func (m *FilesModel) MoveUp() {
	if m.cursor > 0 {
		m.cursor--
		if m.cursor < m.offset {
			m.offset = m.cursor
		}
	}
}

func (m *FilesModel) MoveDown() {
	if m.cursor < len(m.files)-1 {
		m.cursor++
		if m.cursor >= m.offset+m.height {
			m.offset = m.cursor - m.height + 1
		}
	}
}

func (m *FilesModel) PageUp() {
	m.cursor -= m.height
	if m.cursor < 0 {
		m.cursor = 0
	}
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
}

func (m *FilesModel) PageDown() {
	last := len(m.files) - 1
	m.cursor += m.height
	if m.cursor > last {
		m.cursor = last
	}
	if m.cursor >= m.offset+m.height {
		m.offset = m.cursor - m.height + 1
	}
}

func (m *FilesModel) Selected() *apk.FileEntry {
	if len(m.files) == 0 {
		return nil
	}
	return &m.files[m.cursor]
}

const sizeColWidth = 10 // wide enough for 9-digit byte counts (up to ~500 MB)

func (m FilesModel) View(active bool) string {
	if len(m.files) == 0 {
		return "No files"
	}

	nameWidth := m.width - 2 - 1 - sizeColWidth // 2=prefix, 1=gap, 9=size
	showSize := nameWidth >= 10
	if !showSize {
		nameWidth = m.width - 2
	}

	var b strings.Builder
	end := m.offset + m.height
	if end > len(m.files) {
		end = len(m.files)
	}

	for i := m.offset; i < end; i++ {
		f := m.files[i]
		isCursor := i == m.cursor

		displayName := f.Name
		if f.IsDir && f.Name != ".." {
			displayName += "/"
		}
		// Pad name to nameWidth so the size column stays fixed regardless of filename length.
		displayName = fmt.Sprintf("%-*s", nameWidth, truncateAt(displayName, nameWidth))

		var prefix string
		if isCursor && active {
			prefix = selectedStyle.Render("▸ ")
		} else if isCursor {
			prefix = normalStyle.Bold(true).Render("▸ ")
		} else {
			prefix = "  "
		}

		var nameRendered string
		if f.IsDir {
			nameRendered = dirStyle.Render(displayName)
		} else if isCursor && active {
			nameRendered = selectedStyle.Render(displayName)
		} else if isCursor {
			nameRendered = normalStyle.Bold(true).Render(displayName)
		} else {
			nameRendered = normalStyle.Render(displayName)
		}

		if showSize && !f.IsDir {
			sizeStr := fmt.Sprintf("%*d", sizeColWidth, f.Size)
			b.WriteString(prefix + nameRendered + sizeStyle.Render(sizeStr))
		} else {
			b.WriteString(prefix + nameRendered)
		}

		if i < end-1 {
			b.WriteString("\n")
		}
	}

	b.WriteString("\n")
	b.WriteString(statusStyle.Render(fmt.Sprintf(" %d/%d", m.cursor+1, len(m.files))))
	return b.String()
}

// truncateAt truncates s to at most maxLen bytes (ASCII assumed).
func truncateAt(s string, maxLen int) string {
	if maxLen <= 0 {
		return ""
	}
	if len(s) <= maxLen {
		return s
	}
	if maxLen > 3 {
		return s[:maxLen-3] + "..."
	}
	return s[:maxLen]
}
