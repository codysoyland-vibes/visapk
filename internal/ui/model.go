package ui

import (
	"fmt"
	"io"

	"github.com/atotto/clipboard"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/codysoyland-vibes/visapk/internal/apk"
	"github.com/codysoyland-vibes/visapk/internal/render"
)

// Focus represents which pane has focus.
type Focus int

const (
	FocusPackages Focus = iota
	FocusFiles
	FocusViewer
	FocusCommands
)

// ViewMode represents the rendering mode for column 3.
type ViewMode int

const (
	ViewMetadata ViewMode = iota
	ViewHexdump
	ViewRawText
)

// Messages for async operations.
type packagesLoadedMsg struct {
	packages []apk.Package
	err      error
}

type filesLoadedMsg struct {
	files []apk.FileEntry
	err   error
}

type fileContentMsg struct {
	content  string
	rawBytes []byte
	filename string
	err      error
}

type clipboardMsg struct {
	err error
}

// Model is the root Bubble Tea model.
type Model struct {
	// State
	focus          Focus
	viewMode       ViewMode
	columnsVisible int
	loading        bool
	statusMsg      string

	// Repo
	repo *apk.Repository

	// Child models
	packages PackagesModel
	files    FilesModel
	viewer   ViewerModel
	commands CommandsModel
	spinner  spinner.Model

	// Cached raw bytes for view mode switching.
	rawBytes    []byte
	rawFilename string

	// Selected package for tracking.
	selectedPkg *apk.Package

	// Layout
	width  int
	height int
}

func NewModel(repoSource string) Model {
	s := spinner.New()
	s.Spinner = spinner.Dot

	return Model{
		repo:           apk.NewRepository(repoSource),
		focus:          FocusPackages,
		columnsVisible: 1,
		packages:       NewPackagesModel(),
		files:          NewFilesModel(),
		viewer:         NewViewerModel(),
		commands:       NewCommandsModel(),
		spinner:        s,
		loading:        true,
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		m.spinner.Tick,
		m.loadPackages(),
	)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.updateLayout()
		return m, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case packagesLoadedMsg:
		m.loading = false
		if msg.err != nil {
			m.statusMsg = fmt.Sprintf("Error: %v", msg.err)
			return m, nil
		}
		m.packages.SetPackages(msg.packages)
		m.statusMsg = fmt.Sprintf("Loaded %d packages", len(msg.packages))
		m.updateCommands()
		return m, nil

	case filesLoadedMsg:
		m.loading = false
		if msg.err != nil {
			m.statusMsg = fmt.Sprintf("Error: %v", msg.err)
			return m, nil
		}
		m.files.SetFiles(msg.files)
		m.columnsVisible = 2
		m.focus = FocusFiles
		m.updateLayout()
		m.updateCommands()
		return m, nil

	case fileContentMsg:
		m.loading = false
		if msg.err != nil {
			m.statusMsg = fmt.Sprintf("Error: %v", msg.err)
			return m, nil
		}
		m.rawBytes = msg.rawBytes
		m.rawFilename = msg.filename
		m.viewer.SetContent(msg.content)
		m.columnsVisible = 3
		m.focus = FocusViewer
		m.updateLayout()
		m.updateCommands()
		return m, nil

	case clipboardMsg:
		if msg.err != nil {
			m.statusMsg = fmt.Sprintf("Clipboard error: %v", msg.err)
		} else {
			m.statusMsg = "Copied to clipboard!"
		}
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)
	}

	return m, nil
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Global keys.
	switch {
	case key.Matches(msg, keys.Quit):
		return m, tea.Quit

	case key.Matches(msg, keys.Back):
		if m.packages.searching {
			m.packages.StopSearch()
			m.updateCommands()
			return m, nil
		}
		return m.goBack(), nil

	case key.Matches(msg, keys.Tab):
		if m.focus == FocusCommands {
			// Tab back to the rightmost column.
			m.focus = Focus(m.columnsVisible - 1)
		} else {
			m.focus = FocusCommands
		}
		return m, nil
	}

	// View mode toggles (only when column 3 is visible).
	if m.columnsVisible >= 3 {
		switch {
		case key.Matches(msg, keys.Metadata):
			if m.viewMode != ViewMetadata {
				m.viewMode = ViewMetadata
				m.rerender()
				m.updateCommands()
			}
			return m, nil
		case key.Matches(msg, keys.Hexdump):
			if m.viewMode != ViewHexdump {
				m.viewMode = ViewHexdump
				m.rerender()
				m.updateCommands()
			}
			return m, nil
		case key.Matches(msg, keys.RawText):
			if m.viewMode != ViewRawText {
				m.viewMode = ViewRawText
				m.rerender()
				m.updateCommands()
			}
			return m, nil
		}
	}

	// Focus-specific keys.
	switch m.focus {
	case FocusPackages:
		return m.handlePackagesKey(msg)
	case FocusFiles:
		return m.handleFilesKey(msg)
	case FocusViewer:
		return m.handleViewerKey(msg)
	case FocusCommands:
		return m.handleCommandsKey(msg)
	}

	return m, nil
}

func (m Model) handlePackagesKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.packages.searching {
		switch msg.Type {
		case tea.KeyRunes:
			for _, r := range msg.Runes {
				m.packages.SearchAppend(r)
			}
			m.updateCommands()
			return m, nil
		case tea.KeyBackspace:
			m.packages.SearchBackspace()
			m.updateCommands()
			return m, nil
		}
		// Navigation keys (Up/Down/PageUp/PageDown/Enter) fall through.
	}

	switch {
	case key.Matches(msg, keys.Search):
		m.packages.StartSearch()
		m.updateCommands()
	case key.Matches(msg, keys.Up):
		m.packages.MoveUp()
		m.updateCommands()
	case key.Matches(msg, keys.Down):
		m.packages.MoveDown()
		m.updateCommands()
	case key.Matches(msg, keys.PageUp):
		m.packages.PageUp()
		m.updateCommands()
	case key.Matches(msg, keys.PageDown):
		m.packages.PageDown()
		m.updateCommands()
	case key.Matches(msg, keys.Enter), key.Matches(msg, keys.Right):
		pkg := m.packages.Selected()
		if pkg != nil {
			m.selectedPkg = pkg
			m.loading = true
			m.statusMsg = fmt.Sprintf("Loading %s...", pkg.APKFile)
			return m, m.loadFiles(*pkg)
		}
	}
	return m, nil
}

func (m Model) handleFilesKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, keys.Up):
		m.files.MoveUp()
		m.updateCommands()
	case key.Matches(msg, keys.Down):
		m.files.MoveDown()
		m.updateCommands()
	case key.Matches(msg, keys.PageUp):
		m.files.PageUp()
		m.updateCommands()
	case key.Matches(msg, keys.PageDown):
		m.files.PageDown()
		m.updateCommands()
	case key.Matches(msg, keys.Left):
		m.focus = FocusPackages
	case key.Matches(msg, keys.Enter), key.Matches(msg, keys.Right):
		file := m.files.Selected()
		if file != nil && file.IsDir {
			m.files.EnterDir(file.Name)
			m.updateCommands()
		} else if file != nil {
			fullName := m.files.CurrentDir() + file.Name
			m.loading = true
			m.statusMsg = fmt.Sprintf("Loading %s...", fullName)
			fullFile := *file
			fullFile.Name = fullName
			return m, m.loadFileContent(*m.selectedPkg, fullFile)
		}
	}
	return m, nil
}

func (m Model) handleViewerKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, keys.Up):
		m.viewer.ScrollUp()
	case key.Matches(msg, keys.Down):
		m.viewer.ScrollDown()
	case key.Matches(msg, keys.PageUp):
		m.viewer.PageUp()
	case key.Matches(msg, keys.PageDown):
		m.viewer.PageDown()
	case key.Matches(msg, keys.Left):
		m.focus = FocusFiles
	case key.Matches(msg, keys.Right):
		m.focus = FocusCommands
	}
	return m, nil
}

func (m Model) handleCommandsKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, keys.Up):
		m.commands.MoveUp()
	case key.Matches(msg, keys.Down):
		m.commands.MoveDown()
	case key.Matches(msg, keys.Left):
		// Go back to rightmost column.
		m.focus = Focus(m.columnsVisible - 1)
	case key.Matches(msg, keys.Enter):
		cmd := m.commands.Selected()
		if cmd != nil {
			return m, func() tea.Msg {
				return clipboardMsg{err: clipboard.WriteAll(cmd.Command)}
			}
		}
	}
	return m, nil
}

func (m Model) goBack() Model {
	switch m.columnsVisible {
	case 3:
		m.columnsVisible = 2
		m.focus = FocusFiles
		m.rawBytes = nil
		m.rawFilename = ""
		m.viewMode = ViewMetadata
	case 2:
		m.columnsVisible = 1
		m.focus = FocusPackages
		m.selectedPkg = nil
	}
	m.updateLayout()
	m.updateCommands()
	return m
}

func (m *Model) rerender() {
	if m.rawBytes == nil {
		return
	}
	content := render.RenderForMode(m.viewMode == ViewHexdump, m.viewMode == ViewRawText, m.rawFilename, m.rawBytes, m.viewer.width)
	m.viewer.SetContent(content)
}

func (m *Model) updateLayout() {
	// Reserve lines for: repo header (1), status (1), command bar (~4), borders.
	cmdBarHeight := len(m.commands.commands) + 2
	if cmdBarHeight < 3 {
		cmdBarHeight = 3
	}
	// Budget: 1 (header) + columnHeight + 2 (col borders) + cmdBarHeight + 1 (status) + 1 (help) = m.height
	columnHeight := m.height - cmdBarHeight - 5
	if columnHeight < 5 {
		columnHeight = 5
	}

	widths := columnWidths(m.width, m.columnsVisible)

	if len(widths) > 0 {
		m.packages.SetSize(widths[0], columnHeight)
	}
	if len(widths) > 1 {
		m.files.SetSize(widths[1], columnHeight)
	}
	if len(widths) > 2 {
		m.viewer.SetSize(widths[2], columnHeight)
	}
	m.commands.SetWidth(m.width - 4)
}

func (m *Model) updateCommands() {
	var pkg *apk.Package
	var file *apk.FileEntry
	if m.selectedPkg != nil {
		pkg = m.selectedPkg
	}
	if m.columnsVisible >= 2 {
		if sel := m.files.Selected(); sel != nil && !sel.IsDir {
			full := *sel
			full.Name = m.files.CurrentDir() + sel.Name
			file = &full
		}
	}
	cmds := GenerateCommands(m.repo, pkg, file, m.viewMode)
	m.commands.SetCommands(cmds)
}

// Async commands.

func (m *Model) loadPackages() tea.Cmd {
	repo := m.repo
	return func() tea.Msg {
		pkgs, err := repo.LoadPackages()
		return packagesLoadedMsg{packages: pkgs, err: err}
	}
}

func (m *Model) loadFiles(pkg apk.Package) tea.Cmd {
	repo := m.repo
	return func() tea.Msg {
		rc, err := repo.FetchAPK(pkg)
		if err != nil {
			return filesLoadedMsg{err: err}
		}
		defer rc.Close()

		data, err := io.ReadAll(rc)
		if err != nil {
			return filesLoadedMsg{err: fmt.Errorf("reading APK: %w", err)}
		}

		files, err := apk.ExtractFileList(io.NopCloser(
			ioReaderFromBytes(data),
		))
		return filesLoadedMsg{files: files, err: err}
	}
}

func (m *Model) loadFileContent(pkg apk.Package, file apk.FileEntry) tea.Cmd {
	repo := m.repo
	return func() tea.Msg {
		rc, err := repo.FetchAPK(pkg)
		if err != nil {
			return fileContentMsg{err: err}
		}
		defer rc.Close()

		raw, err := apk.ExtractFile(rc, file.Name)
		if err != nil {
			return fileContentMsg{err: err}
		}

		content := render.RenderForMode(false, false, file.Name, raw, 80)
		return fileContentMsg{
			content:  content,
			rawBytes: raw,
			filename: file.Name,
		}
	}
}

func ioReaderFromBytes(b []byte) io.Reader {
	return &bytesReader{data: b, pos: 0}
}

type bytesReader struct {
	data []byte
	pos  int
}

func (r *bytesReader) Read(p []byte) (int, error) {
	if r.pos >= len(r.data) {
		return 0, io.EOF
	}
	n := copy(p, r.data[r.pos:])
	r.pos += n
	return n, nil
}

// View renders the full UI.
func (m Model) View() string {
	if m.width == 0 {
		return "Initializing..."
	}

	var sections []string

	// Repo header.
	header := repoStyle.Render(fmt.Sprintf("Repository: %s", m.repo.Source()))
	sections = append(sections, header)

	// Loading state.
	if m.loading && m.columnsVisible == 1 && len(m.packages.filtered) == 0 {
		sections = append(sections, fmt.Sprintf(" %s Loading packages...", m.spinner.View()))
		return lipgloss.JoinVertical(lipgloss.Left, sections...)
	}

	// Columns.
	widths := columnWidths(m.width, m.columnsVisible)
	cmdBarHeight := len(m.commands.commands) + 2
	if cmdBarHeight < 3 {
		cmdBarHeight = 3
	}
	// Budget: 1 (header) + columnHeight + 2 (col borders) + cmdBarHeight + 1 (status) + 1 (help) = m.height
	columnHeight := m.height - cmdBarHeight - 5
	if columnHeight < 5 {
		columnHeight = 5
	}

	var columns []string
	for i := 0; i < m.columnsVisible; i++ {
		var content string
		isFocused := Focus(i) == m.focus

		switch Focus(i) {
		case FocusPackages:
			content = m.packages.View(isFocused)
		case FocusFiles:
			content = m.files.View(isFocused)
		case FocusViewer:
			content = m.viewer.View()
		}

		style := columnStyle
		if isFocused {
			style = activeColumnStyle
		}
		col := style.Width(widths[i]).Height(columnHeight).Render(content)
		columns = append(columns, col)
	}

	if len(columns) > 0 {
		sections = append(sections, lipgloss.JoinHorizontal(lipgloss.Top, columns...))
	}

	// Command bar.
	cmdStyle := commandBarStyle
	if m.focus == FocusCommands {
		cmdStyle = activeCommandBarStyle
	}
	cmdBar := cmdStyle.Width(m.width - 4).Render(m.commands.View(m.focus == FocusCommands))
	sections = append(sections, cmdBar)

	// Status (always 1 line to keep height predictable).
	if m.loading {
		sections = append(sections, statusStyle.Render(m.spinner.View()+" "+m.statusMsg))
	} else {
		sections = append(sections, statusStyle.Render(m.statusMsg))
	}

	// Help line.
	helpText := "q: quit  ←→: navigate  enter: select  esc: back  tab: commands  /: search  m/x/t: view mode"
	if m.packages.searching {
		helpText = "esc: cancel search  ↑↓: navigate  enter: select"
	}
	help := statusStyle.Render(helpText)
	sections = append(sections, help)

	return lipgloss.JoinVertical(lipgloss.Left, sections...)
}
