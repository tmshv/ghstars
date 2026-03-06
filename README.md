# ghstars

A terminal-based interactive browser for your GitHub starred repositories.

## Requirements

- Go
- GitHub Personal Access Token

## Setup

Copy `.env.example` to `.env` and fill in your token:

```bash
cp .env.example .env
```

```
GITHUB_TOKEN=your_token_here
```

## Build

```bash
go build -v ./...
```

## Run

```bash
# Fetch stars from GitHub API
./ghstars --username <github-user>

# Use cached API responses
./ghstars --username <github-user> --cache
```

## Keybindings

| Key     | Action                        |
|---------|-------------------------------|
| `a`     | Toggle showing archived repos |
| `Enter` | Open selected repo in browser |
| `/`     | Filter repos                  |
