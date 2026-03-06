# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

ghstars is a terminal-based interactive browser for GitHub starred repositories. It provides a TUI (Bubble Tea) to fetch, search, filter, and open starred repos. Requires a GitHub Personal Access Token in a `.env` file (`GITHUB_TOKEN=...`).

## Build & Test Commands

```bash
# Build
go build -v ./...

# Run all tests
go test -v ./...

# Run a single package's tests
go test -v ./icons
go test -v ./set

# Run the app
go run . --username <github-user>
go run . --username <github-user> --cache   # use cached API responses

# Verify CGO-free (pure Go) build and tests
CGO_ENABLED=0 go build -v ./...
CGO_ENABLED=0 go test -v ./...
```

## Architecture

The app follows Bubble Tea's Model-View-Update (Elm) pattern.

**Entry flow:** `main()` → Cobra CLI parsing → `initialModel()` → `tea.NewProgram()` starts the TUI loop.

### Key packages

- **`main`** (`main.go`, `ghfetch.go`) — TUI application. `model` is the Bubble Tea state holding the repo list, filter state, and keybindings. `ghfetch.go` runs async GitHub fetching in a goroutine, sending `AddStarMsg` messages back to the TUI program as stars arrive.
- **`github/`** — GitHub API client. `Github.GetStars()` returns a channel that streams `result` structs (star data + error). Implements file-based caching: each API page is saved as `.gh_<user>_<page>.json` and read back when `--cache` is used.
- **`icons/`** — Maps programming language names to Nerd Font icons via the `LangIcon` interface.
- **`set/`** — Generic `Set[T comparable]` utility.
- **`store/`** — Generic SQLite key-value storage (`Storage[T any]`). Uses `modernc.org/sqlite` (pure Go, CGO-free). Initialized in main but not actively used yet.

### Data flow

GitHub API → channel of `result` → goroutine sends `AddStarMsg` per star → Bubble Tea `Update` appends to `model.items` → list renders filtered/sorted `repoitem` entries.

### TUI keybindings

- `a` — toggle showing archived repos
- `Enter` — open selected repo in browser
- Built-in Bubble Tea list filtering via `/`

## Workflow

- Create a GitHub issue first, then a branch named `issue-<N>` (e.g. `issue-3`)
- PR descriptions: summary only, no test plan section

## CI

GitHub Actions (`.github/workflows/go.yml`): runs `go test` then `go build` on push/PR to master. Releases via GoReleaser (`.goreleaser.yaml`).
