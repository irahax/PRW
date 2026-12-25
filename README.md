# PRW — Percent Release Watcher

<p align="center">
  <img src="https://raw.githubusercontent.com/irahax/PRW/main/_run_user_1000_gvfs_gphoto2_host=Xiaomi_Redmi_13_mfscbmwszl55jvnv_Pictures_100PINT_Pins_c37d76d015781132a27b12c6bff77154.jpg%20%281%29%20%281%29.png" width="112" alt="PRW mark">
</p>

<p align="center">
  <strong>A focused release monitor for the Percent Linux ecosystem.</strong><br>
  Track stable GitHub releases from one clean terminal interface.
</p>

<p align="center">
  <img src="https://img.shields.io/badge/GO-1.26%2B-A51D32?style=flat-square&logo=go&logoColor=white" alt="Go 1.26+">
  <img src="https://img.shields.io/badge/Bubble_Tea-v2-A51D32?style=flat-square" alt="Bubble Tea v2">
  <img src="https://img.shields.io/badge/Lip_Gloss-v2-A51D32?style=flat-square" alt="Lip Gloss v2">
  <img src="https://img.shields.io/badge/License-MIT-A51D32?style=flat-square" alt="MIT License">
</p>

---

## Brand variants

<table>
  <tr>
    <td align="center" width="50%" bgcolor="#111111">
      <img src="https://raw.githubusercontent.com/irahax/PRW/main/_run_user_1000_gvfs_gphoto2_host=Xiaomi_Redmi_13_mfscbmwszl55jvnv_Pictures_100PINT_Pins_c37d76d015781132a27b12c6bff77154.jpg%20%281%29%20%281%29.png" width="220" alt="PRW dark variant">
      <br>
      <strong><span style="color:#ffffff">DARK</span></strong>
      <br>
      <sub><span style="color:#b8b8b8">For dark surfaces</span></sub>
    </td>
    <td align="center" width="50%" bgcolor="#f3f0ec">
      <img src="https://raw.githubusercontent.com/irahax/PRW/main/_run_user_1000_gvfs_gphoto2_host=Xiaomi_Redmi_13_mfscbmwszl55jvnv_Pictures_100PINT_Pins_c37d76d015781132a27b12c6bff77154.jpg%20%282%29%20%281%29.png" width="220" alt="PRW light variant">
      <br>
      <strong><span style="color:#25211e">LIGHT</span></strong>
      <br>
      <sub><span style="color:#5d554e">For light surfaces</span></sub>
    </td>
  </tr>
</table>

<p align="center">
  <strong>Brand accent</strong><br>
  <code>#a51d32</code>
</p>

## Overview

PRW is an interactive terminal application that checks the latest stable release published by a list of GitHub repositories. It is designed to keep the Percent Linux project repositories easy to monitor without opening each repository manually.

## Features

- Interactive terminal UI with keyboard navigation.
- Checks the latest stable release for every configured repository.
- Refreshes release information without restarting.
- Shows release tags, publication dates, and release links.
- Supports plain-text and JSON output for scripts.
- Optional `GITHUB_TOKEN` authentication for a higher GitHub API rate limit.
- Offline unit tests using local HTTP test servers.

## Stack

| Component | Technology |
| --- | --- |
| Language | Go 1.26+ |
| Terminal UI | [Bubble Tea v2](https://github.com/charmbracelet/bubbletea) |
| Styling | [Lip Gloss v2](https://github.com/charmbracelet/lipgloss) |
| Release data | GitHub REST API |

## Installation

### Requirements

- Go 1.26 or later.
- A terminal with interactive input for the TUI.

### Build from source

```sh
git clone https://github.com/irahax/PRW.git
cd PRW
go mod tidy
go build -trimpath -o prw .
```

Run the application:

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

The default repository list is stored in `config/repos.json`. Edit that file to change the repositories displayed by PRW.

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

Print the version:

```sh
./prw --version
```

For authenticated requests, set a GitHub token in the environment:

```sh
export GITHUB_TOKEN=your_github_token
./prw
```

Public repositories can be checked without authentication.

## Development

```sh
go test -race ./...
go vet ./...
go build ./...
```

Tests use local HTTP test servers and do not contact GitHub.

## GitHub API

PRW reads the following endpoint for each configured repository:

```text
GET https://api.github.com/repos/{owner}/{repo}/releases/latest
```

A `404` response is treated as “no stable release found”. PRW only reads release information and does not modify repositories.

## License

MIT. See [LICENSE](LICENSE).
