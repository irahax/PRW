package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const (
	version       = "0.1.0"
	defaultAPIURL = "https://api.github.com"
	apiVersion    = "2022-11-28"
	userAgent     = "PRW/" + version + " (+https://github.com/irahax/PRW)"
)

var repositoryPattern = regexp.MustCompile("^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$")

type Release struct {
	Repository  string `json:"repository"`
	TagName     string `json:"tag_name"`
	Name        string `json:"name"`
	HTMLURL     string `json:"html_url"`
	PublishedAt string `json:"published_at,omitempty"`
	Prerelease  bool   `json:"prerelease"`
}

type apiRelease struct {
	TagName     string `json:"tag_name"`
	Name        string `json:"name"`
	HTMLURL     string `json:"html_url"`
	PublishedAt string `json:"published_at"`
	Prerelease  bool   `json:"prerelease"`
}

type Result struct {
	Repository string   `json:"repository"`
	Status     string   `json:"status"`
	Release    *Release `json:"release"`
	Error      string   `json:"error,omitempty"`
}

type Config struct {
	Repositories []string `json:"repositories"`
}

type GitHubClient struct {
	HTTPClient *http.Client
	BaseURL    string
	Token      string
}

func NewGitHubClient(token string) *GitHubClient {
	return &GitHubClient{
		HTTPClient: &http.Client{Timeout: 15 * time.Second},
		BaseURL:    defaultAPIURL,
		Token:      token,
	}
}

func validateRepository(value string) (string, error) {
	repository := strings.TrimSpace(value)
	if !repositoryPattern.MatchString(repository) {
		return "", fmt.Errorf("invalid repository %q: expected OWNER/REPOSITORY", value)
	}
	for _, part := range strings.Split(repository, "/") {
		if part == "." || part == ".." || strings.Trim(part, ".") == "" {
			return "", fmt.Errorf("invalid repository %q: owner and repository must be valid path segments", value)
		}
	}
	return repository, nil
}

func loadRepositories(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %q: %w", path, err)
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("parse config %q: %w", path, err)
	}
	if len(config.Repositories) == 0 {
		return nil, errors.New("config must contain at least one repository")
	}

	seen := make(map[string]struct{}, len(config.Repositories))
	repositories := make([]string, 0, len(config.Repositories))
	for _, item := range config.Repositories {
		repository, err := validateRepository(item)
		if err != nil {
			return nil, err
		}
		if _, exists := seen[repository]; exists {
			continue
		}
		seen[repository] = struct{}{}
		repositories = append(repositories, repository)
	}
	return repositories, nil
}

func (client *GitHubClient) LatestRelease(ctx context.Context, repository string) (*Release, error) {
	repository, err := validateRepository(repository)
	if err != nil {
		return nil, err
	}
	if client == nil || client.HTTPClient == nil {
		return nil, errors.New("GitHub HTTP client is not configured")
	}

	baseURL := strings.TrimRight(client.BaseURL, "/")
	if baseURL == "" {
		baseURL = defaultAPIURL
	}
	parts := strings.Split(repository, "/")
	endpoint := baseURL + "/repos/" + url.PathEscape(parts[0]) + "/" + url.PathEscape(parts[1]) + "/releases/latest"

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("create GitHub request: %w", err)
	}
	request.Header.Set("Accept", "application/vnd.github+json")
	request.Header.Set("X-GitHub-Api-Version", apiVersion)
	request.Header.Set("User-Agent", userAgent)
	if client.Token != "" {
		request.Header.Set("Authorization", "Bearer "+client.Token)
	}

	response, err := client.HTTPClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("request GitHub release for %s: %w", repository, err)
	}
	defer response.Body.Close()

	if response.StatusCode == http.StatusNotFound {
		return nil, nil
	}
	if response.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(response.Body, 1<<20))
		if response.StatusCode == http.StatusForbidden && response.Header.Get("X-RateLimit-Remaining") == "0" {
			return nil, errors.New("GitHub API rate limit reached; set GITHUB_TOKEN for authenticated requests")
		}
		message := strings.TrimSpace(string(body))
		if message == "" {
			message = response.Status
		}
		return nil, fmt.Errorf("GitHub API returned %s: %s", response.Status, message)
	}

	var payload apiRelease
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&payload); err != nil {
		return nil, fmt.Errorf("decode GitHub release for %s: %w", repository, err)
	}
	if payload.TagName == "" || payload.HTMLURL == "" {
		return nil, fmt.Errorf("GitHub response for %s is missing required release fields", repository)
	}
	name := payload.Name
	if name == "" {
		name = payload.TagName
	}

	return &Release{
		Repository:  repository,
		TagName:     payload.TagName,
		Name:        name,
		HTMLURL:     payload.HTMLURL,
		PublishedAt: payload.PublishedAt,
		Prerelease:  payload.Prerelease,
	}, nil
}

func fetchResults(ctx context.Context, client *GitHubClient, repositories []string) []Result {
	results := make([]Result, 0, len(repositories))
	for _, repository := range repositories {
		release, err := client.LatestRelease(ctx, repository)
		if err != nil {
			results = append(results, Result{Repository: repository, Status: "error", Error: err.Error()})
			continue
		}
		if release == nil {
			results = append(results, Result{Repository: repository, Status: "no-release"})
			continue
		}
		results = append(results, Result{Repository: repository, Status: "released", Release: release})
	}
	return results
}

func printResults(stdout, stderr io.Writer, results []Result, jsonOutput bool) int {
	if jsonOutput {
		encoder := json.NewEncoder(stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(results); err != nil {
			fmt.Fprintf(stderr, "prw: encode JSON: %v\n", err)
			return 1
		}
	} else {
		for _, result := range results {
			switch result.Status {
			case "released":
				date := result.Release.PublishedAt
				if date == "" {
					date = "publication date unavailable"
				}
				fmt.Fprintf(stdout, "%s: %s — %s\n  %s\n", result.Repository, result.Release.TagName, date, result.Release.HTMLURL)
			case "no-release":
				fmt.Fprintf(stdout, "%s: no stable release published yet\n", result.Repository)
			case "error":
				fmt.Fprintf(stderr, "%s: ERROR — %s\n", result.Repository, result.Error)
			}
		}
	}
	for _, result := range results {
		if result.Status == "error" {
			return 1
		}
	}
	return 0
}

func isTerminal() bool {
	info, err := os.Stdin.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

type releasesLoadedMsg struct {
	results []Result
}

type tuiModel struct {
	client       *GitHubClient
	repositories []string
	results      []Result
	cursor       int
	width        int
	loading      bool
	lastChecked  time.Time
}

func newTUIModel(client *GitHubClient, repositories []string) tuiModel {
	return tuiModel{
		client:       client,
		repositories: append([]string(nil), repositories...),
		loading:      true,
	}
}

func (m tuiModel) loadReleases() tea.Cmd {
	client := m.client
	repositories := append([]string(nil), m.repositories...)
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		return releasesLoadedMsg{results: fetchResults(ctx, client, repositories)}
	}
}

func (m tuiModel) Init() tea.Cmd {
	return m.loadReleases()
}

func (m tuiModel) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	switch message := message.(type) {
	case tea.WindowSizeMsg:
		m.width = message.Width
	case releasesLoadedMsg:
		m.results = message.results
		m.loading = false
		m.lastChecked = time.Now()
	case tea.KeyPressMsg:
		switch message.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.repositories)-1 {
				m.cursor++
			}
		case "r":
			if !m.loading {
				m.loading = true
				return m, m.loadReleases()
			}
		}
	}
	return m, nil
}

func truncateText(value string, max int) string {
	if max <= 0 {
		return ""
	}
	runes := []rune(value)
	if len(runes) <= max {
		return value
	}
	if max == 1 {
		return "…"
	}
	return string(runes[:max-1]) + "…"
}

func displayReleaseDate(value string) string {
	if value == "" {
		return "Not provided"
	}
	published, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return value
	}
	return published.UTC().Format("02 Jan 2006 · 15:04 UTC")
}

func (m tuiModel) View() tea.View {
	width := m.width
	if width < 56 {
		width = 56
	}
	if width > 104 {
		width = 104
	}

	contentWidth := width - 4
	accent := lipgloss.Color("#a51d32")
	cream := lipgloss.Color("#E8DCC8")
	muted := lipgloss.Color("#A89B8B")
	brown := lipgloss.Color("#30271E")
	border := lipgloss.Color("#6D5E4F")
	gold := lipgloss.Color("#D5B477")
	errorColor := lipgloss.Color("#D98275")
	softRed := lipgloss.Color("#6E2632")

	brand := lipgloss.NewStyle().
		Foreground(accent).
		Bold(true).
		Render("PRW")
	wordmark := lipgloss.NewStyle().
		Foreground(cream).
		Bold(true).
		Render(" / PERCENT RELEASE WATCHER")
	header := lipgloss.JoinHorizontal(lipgloss.Center, brand, wordmark)
	subtitle := lipgloss.NewStyle().
		Foreground(muted).
		Render("A focused view of what shipped across your GitHub repositories.")

	rule := lipgloss.NewStyle().
		Foreground(accent).
		Render(strings.Repeat("━", contentWidth))

	releasedCount, emptyCount, errorCount := 0, 0, 0
	for _, result := range m.results {
		switch result.Status {
		case "released":
			releasedCount++
		case "no-release":
			emptyCount++
		case "error":
			errorCount++
		}
	}
	summaryText := fmt.Sprintf(
		"%d REPOSITORIES   %d RELEASED   %d EMPTY   %d ERRORS",
		len(m.repositories), releasedCount, emptyCount, errorCount,
	)
	if m.loading && len(m.results) == 0 {
		summaryText = fmt.Sprintf("%d REPOSITORIES   CHECKING GITHUB…", len(m.repositories))
	}
	summary := lipgloss.NewStyle().
		Foreground(cream).
		Bold(true).
		Render(summaryText)

	innerWidth := contentWidth - 8
	nameWidth := innerWidth - 21
	if nameWidth < 12 {
		nameWidth = 12
	}
	badgeWidth := innerWidth - nameWidth - 3
	if badgeWidth < 10 {
		badgeWidth = 10
	}

	rows := make([]string, 0, len(m.repositories))
	for index, repository := range m.repositories {
		selected := index == m.cursor
		marker := "  "
		nameStyle := lipgloss.NewStyle().Foreground(cream)
		if selected {
			marker = lipgloss.NewStyle().Foreground(accent).Bold(true).Render("› ")
			nameStyle = nameStyle.Bold(true).Foreground(cream)
		}

		label := "WAITING"
		labelStyle := lipgloss.NewStyle().
			Foreground(muted).
			Background(brown).
			Bold(true).
			Padding(0, 1)
		if m.loading && (len(m.results) == 0 || index >= len(m.results)) {
			label = "CHECKING"
			labelStyle = lipgloss.NewStyle().
				Foreground(gold).
				Background(brown).
				Bold(true).
				Padding(0, 1)
		} else if index < len(m.results) {
			result := m.results[index]
			switch result.Status {
			case "released":
				label = "RELEASED " + result.Release.TagName
				labelStyle = lipgloss.NewStyle().
					Foreground(cream).
					Background(accent).
					Bold(true).
					Padding(0, 1)
			case "no-release":
				label = "NO STABLE RELEASE"
				labelStyle = lipgloss.NewStyle().
					Foreground(muted).
					Background(brown).
					Bold(true).
					Padding(0, 1)
			case "error":
				label = "ERROR"
				labelStyle = lipgloss.NewStyle().
					Foreground(errorColor).
					Background(softRed).
					Bold(true).
					Padding(0, 1)
			}
		}

		label = truncateText(label, badgeWidth)
		name := nameStyle.Width(nameWidth).Render(truncateText(repository, nameWidth))
		row := marker + name + " " + labelStyle.Render(label)
		if selected {
			row = lipgloss.NewStyle().
				Background(brown).
				Width(innerWidth).
				Padding(0, 1).
				Render(row)
		} else {
			row = lipgloss.NewStyle().
				Width(innerWidth).
				Padding(0, 1).
				Render(row)
		}
		rows = append(rows, row)
	}
	if len(rows) == 0 {
		rows = append(rows, lipgloss.NewStyle().Foreground(muted).Render("No repositories configured."))
	}

	panel := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(accent).
		Padding(1, 1).
		Width(contentWidth - 2).
		Render(strings.Join(rows, "\n"))

	parts := []string{
		header,
		subtitle,
		rule,
		summary,
		panel,
	}

	if m.loading {
		loadingText := "●  Checking GitHub release information…"
		if len(m.results) > 0 {
			loadingText = "●  Refreshing release information…"
		}
		parts = append(parts, lipgloss.NewStyle().Foreground(gold).Bold(true).Render(loadingText))
	} else if m.cursor < len(m.results) {
		result := m.results[m.cursor]
		detailLines := []string{
			lipgloss.NewStyle().Foreground(accent).Bold(true).Render("SELECTED REPOSITORY"),
			lipgloss.NewStyle().Foreground(cream).Bold(true).Render(result.Repository),
		}

		switch result.Status {
		case "released":
			detailLines = append(detailLines,
				lipgloss.NewStyle().Foreground(muted).Render("LATEST RELEASE"),
				lipgloss.NewStyle().Foreground(cream).Bold(true).Render(result.Release.TagName+"  ·  "+result.Release.Name),
				lipgloss.NewStyle().Foreground(muted).Render("Published  "+displayReleaseDate(result.Release.PublishedAt)),
				lipgloss.NewStyle().Foreground(accent).Bold(true).
					Hyperlink(result.Release.HTMLURL).
					Underline(true).
					Render("OPEN RELEASE ON GITHUB ↗"),
			)
		case "no-release":
			detailLines = append(detailLines,
				lipgloss.NewStyle().Foreground(muted).Render("NO STABLE RELEASE"),
				lipgloss.NewStyle().Foreground(cream).Render("This repository has not published a stable release yet."),
			)
		case "error":
			detailLines = append(detailLines,
				lipgloss.NewStyle().Foreground(errorColor).Bold(true).Render("REQUEST ERROR"),
				lipgloss.NewStyle().Foreground(cream).Width(innerWidth).Render(truncateText(result.Error, innerWidth)),
			)
		}

		detail := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(border).
			Padding(0, 1).
			Width(contentWidth - 2).
			Render(strings.Join(detailLines, "\n"))
		parts = append(parts, detail)
	}

	if !m.lastChecked.IsZero() {
		parts = append(parts, lipgloss.NewStyle().
			Foreground(muted).
			Render("LAST CHECKED  "+m.lastChecked.Format("02 Jan 2006 · 15:04:05")))
	}

	keyStyle := lipgloss.NewStyle().
		Foreground(cream).
		Background(brown).
		Bold(true).
		Padding(0, 1)
	footerText := lipgloss.JoinHorizontal(
		lipgloss.Center,
		keyStyle.Render("↑ / ↓"), lipgloss.NewStyle().Foreground(muted).Render(" navigate   "),
		keyStyle.Render("r"), lipgloss.NewStyle().Foreground(muted).Render(" refresh   "),
		keyStyle.Render("q"), lipgloss.NewStyle().Foreground(muted).Render(" quit"),
	)
	parts = append(parts, rule, footerText)

	view := tea.NewView(strings.Join(parts, "\n\n"))
	view.AltScreen = true
	view.WindowTitle = "PRW - Percent Release Watcher"
	return view
}
func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("prw", flag.ContinueOnError)
	flags.SetOutput(stderr)
	configPath := flags.String("config", filepath.Join("config", "repos.json"), "path to the repository JSON config")
	jsonOutput := flags.Bool("json", false, "print machine-readable JSON")
	plainOutput := flags.Bool("plain", false, "print results without opening the interactive TUI")
	showVersion := flags.Bool("version", false, "print version and exit")
	var selected []string
	flags.Func("repo", "repository to check (OWNER/REPOSITORY); repeat for multiple", func(value string) error {
		selected = append(selected, value)
		return nil
	})

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if *showVersion {
		fmt.Fprintf(stdout, "PRW %s\n", version)
		return 0
	}
	if flags.NArg() != 0 {
		fmt.Fprintf(stderr, "prw: unexpected arguments: %s\n", strings.Join(flags.Args(), " "))
		return 2
	}

	repositories := make([]string, 0)
	if len(selected) > 0 {
		seen := make(map[string]struct{}, len(selected))
		for _, item := range selected {
			repository, err := validateRepository(item)
			if err != nil {
				fmt.Fprintf(stderr, "prw: %v\n", err)
				return 2
			}
			if _, exists := seen[repository]; exists {
				continue
			}
			seen[repository] = struct{}{}
			repositories = append(repositories, repository)
		}
	} else {
		var err error
		repositories, err = loadRepositories(*configPath)
		if err != nil {
			fmt.Fprintf(stderr, "prw: %v\n", err)
			return 2
		}
	}

	client := NewGitHubClient(os.Getenv("GITHUB_TOKEN"))
	if *jsonOutput || *plainOutput || !isTerminal() {
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		return printResults(stdout, stderr, fetchResults(ctx, client, repositories), *jsonOutput)
	}

	program := tea.NewProgram(newTUIModel(client, repositories))
	if _, err := program.Run(); err != nil {
		fmt.Fprintf(stderr, "prw: TUI stopped: %v\n", err)
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
