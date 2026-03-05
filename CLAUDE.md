# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project

visapk is a terminal UI (TUI) for browsing Alpine Linux APK repositories and packages, inspired by dag.dev. Written in Go 1.25.0 using the Charmbracelet ecosystem (bubbletea, bubbles, lipgloss).

## Commands

```bash
# Build
go build ./cmd/visapk

# Run (takes a repo URL or local path as argument)
go run ./cmd/visapk https://dl-cdn.alpinelinux.org/alpine/v3.21/main/x86_64

# Test
go test ./...

# Tidy modules
go mod tidy
```

## Architecture

The app follows Bubble Tea's **Model-Update-View** (Elm-inspired) pattern. All UI state flows through message passing—async operations return `tea.Cmd` functions that produce typed messages.

### Key packages

- **`cmd/visapk/`** — Entry point. Takes a single argument (repo URL or local path).
- **`internal/apk/`** — APK repository handling: APKINDEX parsing, APK tar.gz extraction, HTTP/local fetching. The `Repository` type auto-detects remote vs local sources.
- **`internal/render/`** — Content rendering with a `Renderer` interface. Detects file type by filename then content (PKGINFO, X.509 certs, JSON, hexdump, plain text). Three view modes: metadata, hexdump, raw text.
- **`internal/ui/`** — TUI components. Root `Model` orchestrates three column sub-models via focus-based state machine:
  - `FocusPackages` → `FocusFiles` → `FocusViewer` (progressive column reveal)
  - `FocusCommands` for the command bar
  - Each column is its own model (`PackagesModel`, `FilesModel`, `ViewerModel`, `CommandsModel`)

### Layout

Three-column interface: package list (20%) → file list (25%) → content viewer (55%). Columns reveal progressively as the user navigates deeper. The command bar shows equivalent shell commands for the current operation.

### APK format handling

Handles APK v2 format (3 concatenated gzip streams). APKINDEX parsing deduplicates versions per package name, keeping the latest. Version comparison is semantic-aware.
