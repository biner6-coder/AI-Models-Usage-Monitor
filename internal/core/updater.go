package core

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

const (
	GitHubRepoURL    = "https://github.com/biner6-coder/AI-Models-Usage-Monitor"
	GitHubReleasesURL = "https://github.com/biner6-coder/AI-Models-Usage-Monitor/releases"
	githubLatestAPI  = "https://api.github.com/repos/biner6-coder/AI-Models-Usage-Monitor/releases/latest"
)

type UpdateCheckResult struct {
	HasUpdate  bool
	LatestTag  string
	ReleaseURL string
	ErrMsg     string
}

func CheckGitHubUpdate() UpdateCheckResult {
	client := &http.Client{Timeout: 8 * time.Second}
	req, err := http.NewRequest(http.MethodGet, githubLatestAPI, nil)
	if err != nil {
		return UpdateCheckResult{ErrMsg: err.Error()}
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "AI-Models-Usage-Monitor/"+AppVersion)

	resp, err := client.Do(req)
	if err != nil {
		return UpdateCheckResult{ErrMsg: err.Error()}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return UpdateCheckResult{ErrMsg: "HTTP " + resp.Status}
	}

	var payload struct {
		TagName string `json:"tag_name"`
		HTMLURL string `json:"html_url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return UpdateCheckResult{ErrMsg: err.Error()}
	}

	latest := strings.TrimPrefix(strings.TrimSpace(payload.TagName), "v")
	curr := strings.TrimPrefix(AppVersion, "v")
	relURL := payload.HTMLURL
	if relURL == "" {
		relURL = GitHubReleasesURL
	}

	hasNew := latest != "" && compareSemver(latest, curr) > 0
	return UpdateCheckResult{
		HasUpdate:  hasNew,
		LatestTag:  payload.TagName,
		ReleaseURL: relURL,
	}
}

func compareSemver(a, b string) int {
	pa := strings.Split(a, ".")
	pb := strings.Split(b, ".")
	n := len(pa)
	if len(pb) > n {
		n = len(pb)
	}
	for i := 0; i < n; i++ {
		va, vb := 0, 0
		if i < len(pa) {
			va = parseLeadingInt(pa[i])
		}
		if i < len(pb) {
			vb = parseLeadingInt(pb[i])
		}
		if va > vb {
			return 1
		}
		if va < vb {
			return -1
		}
	}
	return 0
}

func parseLeadingInt(s string) int {
	v := 0
	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			v = v*10 + int(s[i]-'0')
		} else {
			break
		}
	}
	return v
}
