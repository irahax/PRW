# PRW

**Percent Release Watcher** is an interactive terminal application for tracking stable GitHub releases across the Percent Linux ecosystem.

Built with **Go**, **Bubble Tea v2**, and **Lip Gloss v2**.

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.26%2B-00ADD8?style=flat-square&logo=go" alt="Go 1.26+">
  <img src="https://img.shields.io/badge/TUI-Bubble%20Tea%20v2-8A5CF6?style=flat-square" alt="Bubble Tea v2">
  <img src="https://img.shields.io/badge/Styling-Lip%20Gloss%20v2-D5B477?style=flat-square" alt="Lip Gloss v2">
  <img src="https://img.shields.io/badge/License-MIT-8FBF9F?style=flat-square" alt="MIT License">
</p>

## Features

- Interactive terminal UI with keyboard navigation.
- Checks the latest stable release for every configured repository.
- Refresh release information without restarting the application.
- Displays release tags, publication dates, and clickable release links in supported terminals.
- Supports plain-text and JSON output for scripts.
- Uses the GitHub REST API and the Go standard library for HTTP and JSON handling.
- Includes offline unit tests using local HTTP test servers.

## Requirements

- Go 1.26 or later.
- A terminal that supports interactive input for the TUI.

Bubble Tea v2 currently requires Go 1.26. PRW uses the v2 module paths:
- `charm.land/bubbletea/v2`
- `charm.land/lipgloss/v2`

## Build

```sh
git clone https://github.com/irahax/PRW.git
cd PRW
go mod tidy
go build -o prw .
```

Run the interactive interface:

```sh
./prw
```

## Controls

| Key | Action |
| --- | --- |
| `↑` / `k` | Select previous repository |
| `↓` / `j` | Select next repository |
| `r` | Refresh release information |
| `q` / `Ctrl+C` | Quit |

## Usage

The default targets are stored in `config/repos.json`. Edit that file to change the repositories displayed by PRW.

Check selected repositories:

```sh
./prw --repo irahax/Aqua --repo irahax/INTIUM
```

Print plain text:

```sh
./prw --plain
```

Print JSON:

```sh
./prw --json
```

Print version:

```sh
./prw --version
```

Public repositories can be checked without authentication. Set `GITHUB_TOKEN` to use an authenticated request and a higher API rate limit:

```sh
export GITHUB_TOKEN=your_github_token
./prw
```

## Development

```sh
go test -race ./...
go vet ./...
go build ./...
```

All tests use local HTTP test servers and do not contact GitHub.

## GitHub API

PRW requests:

```text
GET https://api.github.com/repos/{owner}/{repo}/releases/latest
```

A `404` response is treated as “no stable release found”. PRW only reads public release information; it does not modify repositories.

## License

MIT. See [LICENSE](LICENSE).
