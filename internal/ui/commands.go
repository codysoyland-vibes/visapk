package ui

import (
	"fmt"
	"strings"

	"github.com/codysoyland-vibes/visapk/internal/apk"
)

// Command represents a shell command shown in the command bar.
type Command struct {
	Label   string
	Command string
}

// CommandsModel manages the command bar at the bottom.
type CommandsModel struct {
	commands []Command
	cursor   int
	width    int
}

func NewCommandsModel() CommandsModel {
	return CommandsModel{}
}

func (m *CommandsModel) SetWidth(width int) {
	m.width = width
}

func (m *CommandsModel) SetCommands(cmds []Command) {
	m.commands = cmds
	if m.cursor >= len(cmds) {
		m.cursor = max(0, len(cmds)-1)
	}
}

func (m *CommandsModel) MoveUp() {
	if m.cursor > 0 {
		m.cursor--
	}
}

func (m *CommandsModel) MoveDown() {
	if m.cursor < len(m.commands)-1 {
		m.cursor++
	}
}

func (m *CommandsModel) Selected() *Command {
	if len(m.commands) == 0 {
		return nil
	}
	return &m.commands[m.cursor]
}

func (m *CommandsModel) View(active bool) string {
	if len(m.commands) == 0 {
		return ""
	}

	var b strings.Builder
	for i, cmd := range m.commands {
		label := commandLabelStyle.Render(cmd.Label + ": ")
		val := commandValueStyle.Render(cmd.Command)

		if i == m.cursor && active {
			b.WriteString(selectedStyle.Render("▸ ") + label + val)
		} else {
			b.WriteString("  " + label + val)
		}

		if i < len(m.commands)-1 {
			b.WriteString("\n")
		}
	}

	return b.String()
}

// GenerateCommands creates the shell commands for the current state.
func GenerateCommands(repo *apk.Repository, pkg *apk.Package, file *apk.FileEntry, viewMode ViewMode) []Command {
	var cmds []Command
	source := repo.Source()
	isLocal := !repo.IsRemote()

	fetchCmd := "curl -sL"
	if isLocal {
		fetchCmd = "cat"
	}

	// List packages command.
	cmds = append(cmds, Command{
		Label:   "List packages",
		Command: fmt.Sprintf(`%s %s/APKINDEX.tar.gz | tar -Oxz APKINDEX | awk -F':' '$1 == "P" {printf "%%s-", $2} $1 == "V" {printf "%%s.apk\n", $2}'`, fetchCmd, source),
	})

	if pkg != nil {
		// List files command.
		cmds = append(cmds, Command{
			Label:   "List files",
			Command: fmt.Sprintf("%s %s/%s | tar -tvz", fetchCmd, source, pkg.APKFile),
		})

		if file != nil {
			// Extract file command.
			cmd := fmt.Sprintf("%s %s/%s | tar -Oxz %s", fetchCmd, source, pkg.APKFile, file.Name)

			// Add renderer-specific pipe.
			switch {
			case strings.HasSuffix(file.Name, ".pem") || strings.HasSuffix(file.Name, ".crt"):
				cmd += " | openssl x509 -noout -text"
			case strings.HasSuffix(file.Name, ".pub") || strings.HasSuffix(file.Name, ".rsa"):
				cmd += " | openssl rsa -pubin -text -noout"
			case viewMode == ViewHexdump:
				cmd += " | xxd"
			}

			cmds = append(cmds, Command{
				Label:   "View file",
				Command: cmd,
			})
		}
	}

	return cmds
}
