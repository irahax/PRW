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

func (m tuiModel) View() tea.View {
	width := m.width
	if width < 56 {
		width = 56
	}
	if width > 100 {
		width = 100
	}

	cream := lipgloss.Color("#E8DCC8")
	muted := lipgloss.Color("#A89B8B")
	green := lipgloss.Color("#8FBF9F")
	red := lipgloss.Color("#D98275")
	gold := lipgloss.Color("#D5B477")

	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(cream).
		Background(lipgloss.Color("#30271E")).
		Padding(1, 2).
		Width(width).
		Render("PERCENT  /  RELEASE WATCHER")
	subtitle := lipgloss.NewStyle().
		Foreground(muted).
		Italic(true).
		Render("GitHub release monitor  •  Go / Bubble Tea / Lip Gloss")

	rows := make([]string, 0, len(m.repositories))
	for index, repository := range m.repositories {
		pointer := "  "
		nameStyle := lipgloss.NewStyle().Foreground(cream)
		if index == m.cursor {
			pointer = "› "
			nameStyle = nameStyle.Bold(true).Foreground(green)
		}

		status := lipgloss.NewStyle().Foreground(muted).Render("WAITING")
		if m.loading && len(m.results) == 0 {
			status = lipgloss.NewStyle().Foreground(gold).Render("FETCHING")
		} else if index < len(m.results) {
			result := m.results[index]
			switch result.Status {
			case "released":
				status = lipgloss.NewStyle().Foreground(green).Bold(true).Render("RELEASED  " + result.Release.TagName)
			case "no-release":
				status = lipgloss.NewStyle().Foreground(muted).Render("NO STABLE RELEASE")
			case "error":
				status = lipgloss.NewStyle().Foreground(red).Bold(true).Render("ERROR")
			}
		}
		rows = append(rows, pointer+nameStyle.Render(repository)+"   "+status)
	}
	if len(rows) == 0 {
		rows = append(rows, lipgloss.NewStyle().Foreground(muted).Render("No repositories configured."))
	}

	panel := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#6D5E4F")).
		Padding(1, 2).
		Width(width - 4).
		Render(strings.Join(rows, "\n"))

	parts := []string{title, subtitle, panel}
	if m.loading {
		parts = append(parts, lipgloss.NewStyle().Foreground(gold).Render("Checking GitHub releases…"))
	} else if m.cursor < len(m.results) {
		result := m.results[m.cursor]
		switch result.Status {
		case "released":
			date := result.Release.PublishedAt
			if date == "" {
				date = "Date unavailable"
			}
			link := lipgloss.NewStyle().
				Foreground(green).
				Underline(true).
				Hyperlink(result.Release.HTMLURL).
				Render(result.Release.HTMLURL)
			details := fmt.Sprintf("Latest: %s   Published: %s\n%s", result.Release.Name, date, link)
			parts = append(parts, lipgloss.NewStyle().PaddingLeft(2).Render(details))
		case "no-release":
			parts = append(parts, lipgloss.NewStyle().Foreground(muted).PaddingLeft(2).Render("No stable release has been published for this repository."))
		case "error":
			parts = append(parts, lipgloss.NewStyle().Foreground(red).PaddingLeft(2).Render(result.Error))
		}
	}
	if !m.lastChecked.IsZero() {
		parts = append(parts, lipgloss.NewStyle().Foreground(muted).PaddingLeft(2).Render("Last checked: "+m.lastChecked.Format("2006-01-02 15:04:05")))
	}
	parts = append(parts, lipgloss.NewStyle().Foreground(muted).PaddingLeft(2).Render("↑/↓ navigate   r refresh   q quit"))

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
