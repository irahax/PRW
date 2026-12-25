package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testClient(server *httptest.Server) *GitHubClient {
	client := NewGitHubClient("")
	client.BaseURL = server.URL
	client.HTTPClient = server.Client()
	return client
}

func TestValidateRepository(t *testing.T) {
	t.Parallel()
	valid := []string{"irahax/PRW", "PercentLinux/percent-linux"}
	for _, value := range valid {
		if _, err := validateRepository(value); err != nil {
			t.Errorf("validateRepository(%q): %v", value, err)
		}
	}
	invalid := []string{"", "owner", "/repo", "owner/", "owner/repo/extra", "../repo"}
	for _, value := range invalid {
		if _, err := validateRepository(value); err == nil {
			t.Errorf("validateRepository(%q) expected an error", value)
		}
	}
}

func TestLoadRepositories(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "repos.json")
	data := `{"repositories":["irahax/PRW","irahax/Aqua","irahax/PRW"]}`
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	repositories, err := loadRepositories(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(repositories) != 2 {
		t.Fatalf("got %d repositories, want 2", len(repositories))
	}
	if repositories[0] != "irahax/PRW" || repositories[1] != "irahax/Aqua" {
		t.Fatalf("unexpected repositories: %#v", repositories)
	}
}

func TestLatestRelease(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/irahax/PRW/releases/latest" {
			t.Errorf("unexpected request path: %s", r.URL.Path)
		}
		if r.Header.Get("Accept") != "application/vnd.github+json" {
			t.Errorf("missing GitHub Accept header")
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(apiRelease{
			TagName:     "v1.2.3",
			Name:        "First stable release",
			HTMLURL:     "https://github.com/irahax/PRW/releases/tag/v1.2.3",
			PublishedAt: "2026-12-25T18:00:00Z",
		})
	}))
	defer server.Close()

	release, err := testClient(server).LatestRelease(context.Background(), "irahax/PRW")
	if err != nil {
		t.Fatal(err)
	}
	if release == nil {
		t.Fatal("expected a release, got nil")
	}
	if release.TagName != "v1.2.3" || release.Name != "First stable release" {
		t.Fatalf("unexpected release: %#v", release)
	}
}

func TestLatestReleaseNotFound(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.NotFound(w, nil)
	}))
	defer server.Close()

	release, err := testClient(server).LatestRelease(context.Background(), "irahax/PRW")
	if err != nil {
		t.Fatal(err)
	}
	if release != nil {
		t.Fatalf("expected no release, got %#v", release)
	}
}

func TestLatestReleaseRateLimit(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-RateLimit-Remaining", "0")
		http.Error(w, "rate limited", http.StatusForbidden)
	}))
	defer server.Close()

	_, err := testClient(server).LatestRelease(context.Background(), "irahax/PRW")
	if err == nil || !strings.Contains(err.Error(), "rate limit") {
		t.Fatalf("expected rate limit error, got %v", err)
	}
}

func TestTruncateText(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		text string
		max  int
		want string
	}{
		{name: "unchanged", text: "irahax/PRW", max: 20, want: "irahax/PRW"},
		{name: "truncated", text: "irahax/Percent-User-Repo", max: 12, want: "irahax/Perce…"},
		{name: "single character", text: "PRW", max: 1, want: "…"},
		{name: "zero width", text: "PRW", max: 0, want: ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := truncateText(test.text, test.max); got != test.want {
				t.Fatalf("truncateText(%q, %d) = %q, want %q", test.text, test.max, got, test.want)
			}
		})
	}
}

func TestDisplayReleaseDate(t *testing.T) {
	t.Parallel()
	if got := displayReleaseDate("2026-12-25T18:00:00Z"); got != "25 Dec 2026 · 18:00 UTC" {
		t.Fatalf("displayReleaseDate() = %q", got)
	}
	if got := displayReleaseDate(""); got != "Not provided" {
		t.Fatalf("displayReleaseDate(empty) = %q", got)
	}
	if got := displayReleaseDate("not-a-date"); got != "not-a-date" {
		t.Fatalf("displayReleaseDate(invalid) = %q", got)
	}
}

