<!-- ====================== HEADER ====================== -->

<p align="center">
  <img src="https://raw.githubusercontent.com/irahax/PRW/main/_run_user_1000_gvfs_gphoto2_host=Xiaomi_Redmi_13_mfscbmwszl55jvnv_Pictures_100PINT_Pins_c37d76d015781132a27b12c6bff77154.jpg%20%281%29%20%281%29.png" width="200" alt="PRW logo">
</p>

<p align="center">
  <img src="assets/prw-wordmark.svg" width="300" alt="PRW">
</p>

<p align="center">
  <sub><strong>PERCENT RELEASE WATCHER</strong></sub>
</p>

<p align="center">
  <strong>Know what shipped. Keep your stack in sync.</strong>
  <br>
  A terminal-first release monitor for the Percent Linux ecosystem.
</p>

<p align="center">
  <a href="https://github.com/irahax/PRW/actions/workflows/checks.yml">
    <img src="https://img.shields.io/github/actions/workflow/status/irahax/PRW/checks.yml?branch=main&style=for-the-badge&color=a51d32&label=BUILD" alt="Build status">
  </a>
  <img src="https://img.shields.io/badge/GO-1.26%2B-a51d32?style=for-the-badge&logo=go&logoColor=white" alt="Go 1.26+">
  <img src="https://img.shields.io/badge/BUBBLE_TEA-v2-a51d32?style=for-the-badge" alt="Bubble Tea v2">
  <img src="https://img.shields.io/badge/LIP_GLOSS-v2-a51d32?style=for-the-badge" alt="Lip Gloss v2">
  <img src="https://img.shields.io/github/license/irahax/PRW?style=for-the-badge&color=a51d32" alt="MIT license">
</p>

<p align="center">
  <a href="#overview">Overview</a>
  &nbsp;·&nbsp;
  <a href="#features">Features</a>
  &nbsp;·&nbsp;
  <a href="#quick-start">Quick start</a>
  &nbsp;·&nbsp;
  <a href="#controls">Controls</a>
  &nbsp;·&nbsp;
  <a href="#configuration">Configuration</a>
</p>

---

<!-- ====================== OVERVIEW ====================== -->

## <img src="https://api.iconify.design/lucide/terminal.svg?color=%23a51d32" width="18" height="18" align="absmiddle" alt="Terminal"> Overview

PRW keeps an eye on the latest stable GitHub releases across the Percent Linux ecosystem. Instead of checking every repository by hand, open one focused terminal interface and see what has shipped.

Built in **Go** with **Bubble Tea v2** and **Lip Gloss v2**. Small, direct, and designed for the terminal.

## <img src="https://api.iconify.design/lucide/monitor.svg?color=%23a51d32" width="18" height="18" align="absmiddle" alt="Interface"> Interface

```text
  PRW  /  PERCENT RELEASE WATCHER
  GitHub release monitor

  ╭──────────────────────────────────────────────────────────╮
  │  › irahax/percent-linux       RELEASED   vX.Y.Z           │
  │    irahax/Aqua                RELEASED   vX.Y.Z           │
  │    irahax/INTIUM              NO STABLE RELEASE           │
  │    irahax/Percent-User-Repo   RELEASED   vX.Y.Z           │
  ╰──────────────────────────────────────────────────────────╯

  Latest release  ·  Tag  ·  Published date  ·  Release link

  ↑/↓ navigate     r refresh     q quit
```

<sub>Illustrative layout — release values depend on the repositories you configure.</sub>

---

<!-- ====================== FEATURES ====================== -->

## <img src="https://api.iconify.design/lucide/zap.svg?color=%23a51d32" width="18" height="18" align="absmiddle" alt="Features"> Features

<table>
  <tr>
    <td width="50%" valign="top">
      <img src="https://api.iconify.design/lucide/refresh-cw.svg?color=%23a51d32" width="20" height="20" align="absmiddle" alt="Release checks"> <strong>01 / Live release checks</strong><br>
      Check the latest stable release from each configured GitHub repository.
    </td>
    <td width="50%" valign="top">
      <img src="https://api.iconify.design/lucide/monitor.svg?color=%23a51d32" width="20" height="20" align="absmiddle" alt="Interactive terminal"> <strong>02 / Interactive TUI</strong><br>
      Navigate repositories, inspect release details, and refresh without restarting.
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <img src="https://api.iconify.design/lucide/braces.svg?color=%23a51d32" width="20" height="20" align="absmiddle" alt="Structured output"> <strong>03 / Script-friendly output</strong><br>
      Use plain text or structured JSON when working from scripts.
    </td>
    <td width="50%" valign="top">
      <img src="https://api.iconify.design/lucide/layers.svg?color=%23a51d32" width="20" height="20" align="absmiddle" alt="Lightweight stack"> <strong>04 / Lightweight stack</strong><br>
      Go, Bubble Tea, Lip Gloss, and the GitHub REST API.
    </td>
  </tr>
</table>

## <img src="https://api.iconify.design/lucide/code-2.svg?color=%23a51d32" width="18" height="18" align="absmiddle" alt="Technology"> Technology

<p>
  <a href="https://go.dev/"><img src="https://img.shields.io/badge/ENGINE-GO-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go"></a>
  <a href="https://github.com/charmbracelet/bubbletea"><img src="https://img.shields.io/badge/INTERFACE-BUBBLE_TEA-a51d32?style=flat-square" alt="Bubble Tea"></a>
  <a href="https://github.com/charmbracelet/lipgloss"><img src="https://img.shields.io/badge/STYLING-LIP_GLOSS-a51d32?style=flat-square" alt="Lip Gloss"></a>
  <a href="https://docs.github.com/en/rest"><img src="https://img.shields.io/badge/DATA-GITHUB_API-181717?style=flat-square&logo=github&logoColor=white" alt="GitHub REST API"></a>
</p>

| Layer | Implementation |
|:--|:--|
| Language | Go 1.26+ |
| Terminal interface | [Bubble Tea v2](https://github.com/charmbracelet/bubbletea) |
| Terminal styling | [Lip Gloss v2](https://github.com/charmbracelet/lipgloss) |
| Release source | GitHub REST API |

---

<!-- ====================== QUICK START ====================== -->

## <img src="https://api.iconify.design/lucide/rocket.svg?color=%23a51d32" width="18" height="18" align="absmiddle" alt="Quick start"> Quick start

**Requirements:** Go 1.26 or later.

### 1. Clone

```sh
git clone https://github.com/irahax/PRW.git
cd PRW
```

### 2. Build

```sh
go mod tidy
go build -trimpath -o prw .
```

### 3. Run

```sh
./prw
```

<details>
  <summary><strong>Alternative: run without building</strong></summary>

  ```sh
  go run .
  ```
</details>

---

<!-- ====================== CONTROLS ====================== -->

## <img src="https://api.iconify.design/lucide/keyboard.svg?color=%23a51d32" width="18" height="18" align="absmiddle" alt="Controls"> Controls

| Key | Action |
|:--:|:--|
| `↑` / `k` | Select previous repository |
| `↓` / `j` | Select next repository |
| `r` | Refresh release information |
| `q` / `Ctrl+C` | Quit PRW |

---

<!-- ====================== CONFIGURATION ====================== -->

## <img src="https://api.iconify.design/lucide/settings-2.svg?color=%23a51d32" width="18" height="18" align="absmiddle" alt="Configuration"> Configuration

PRW reads its default repository list from `config/repos.json`.

```json
{
  "repositories": [
    "irahax/percent-linux",
    "irahax/Aqua",
    "irahax/INTIUM",
    "irahax/Percent-User-Repo",
    "irahax/PRW"
  ]
}
```

Edit the list to monitor the repositories you care about.

### Command-line options

| Command | Description |
|:--|:--|
| `./prw` | Open the interactive interface |
| `./prw --repo OWNER/REPO` | Check a selected repository |
| `./prw --plain` | Print plain-text results |
| `./prw --json` | Print JSON results |
| `./prw --version` | Print the PRW version |
| `./prw --help` | Show available options |

### GitHub authentication

Public repositories work without a token. To use authenticated API requests and a higher rate limit, set `GITHUB_TOKEN`:

```sh
export GITHUB_TOKEN=your_github_token
./prw
```

---

<!-- ====================== DEVELOPMENT ====================== -->

## <img src="https://api.iconify.design/lucide/wrench.svg?color=%23a51d32" width="18" height="18" align="absmiddle" alt="Development"> Development

Run the checks locally:

```sh
go test -race ./...
go vet ./...
go build ./...
```

Or use the Makefile:

```sh
make build
make test
make vet
```

Tests use local HTTP test servers and do not contact GitHub.

## <img src="https://api.iconify.design/lucide/git-branch.svg?color=%23a51d32" width="18" height="18" align="absmiddle" alt="Release data"> Release data

PRW reads the GitHub endpoint below for each repository:

```http
GET https://api.github.com/repos/{owner}/{repo}/releases/latest
```

A `404` response means no stable release is available. PRW is read-only: it checks release information and does not modify repositories.

---

<p align="center">
  <strong>PRW</strong><br>
  <sub>Built for the Percent Linux ecosystem.</sub>
  <br><br>
  <a href="https://github.com/irahax/PRW/issues">Report an issue</a>
  &nbsp;·&nbsp;
  <a href="https://github.com/irahax/PRW">Repository</a>
  &nbsp;·&nbsp;
  <a href="LICENSE">MIT License</a>
</p>
