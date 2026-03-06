# ghstars

A terminal-based interactive browser for your GitHub starred repositories.

## Requirements

- Go
- GitHub Personal Access Token

## Install

```bash
go install github.com/tmshv/ghstars@latest
```

## Setup

Set the `GHSTARS_PAT` environment variable. You can use a `.env` file, add it to `.zshrc`, or any other approach you like:

```
GHSTARS_PAT=your_token_here
```

## Run

```bash
# Fetch stars from GitHub API
ghstars --username <github-user>

# Use cached API responses
ghstars --username <github-user> --cache
```

## Keybindings

| Key     | Action                        |
|---------|-------------------------------|
| `a`     | Toggle showing archived repos |
| `Enter` | Open selected repo in browser |
| `/`     | Filter repos                  |
