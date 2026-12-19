// Package remote provides functionality to fetch and download data from online
// Klar repositories.
package remote

import (
	"encoding/json/v2"
	"fmt"
	"net/http"
	"time"
)

// See https://api.github.com/repos/klarlanguage/klar/releases
type GitHubRelease struct {
	TagName     string                `json:"tag_name"`
	Name        string                `json:"name"`
	Body        string                `json:"body"`
	Draft       bool                  `json:"draft"`
	PreRelease  bool                  `json:"prerelease"`
	PublishedAt time.Time             `json:"published_at"`
	UpdatedAt   time.Time             `json:"updated_at"`
	Assets      []*GitHubReleaseAsset `json:"assets"`
}

type GitHubReleaseAsset struct {
	BrowserDownloadURL string `json:"browser_download_url"`
	Name               string `json:"name"`
	Label              string `json:"label"`
	Digest             string `json:"digest"`
	ContentType        string `json:"content_type"`
	Size               int64  `json:"size"`
}

func FetchReleases(repo string) ([]*GitHubRelease, error) {
	res, err := http.Get("https://api.github.com/repos/" + repo + "/releases")
	if err != nil {
		return nil, fmt.Errorf("Couldn't get Klar releases from GitHub: %w", err)
	}
	defer res.Body.Close()
	var releases []*GitHubRelease
	if err := json.UnmarshalRead(res.Body, &releases); err != nil {
		return nil, fmt.Errorf("Couldn't decode Klar release list: %w", err)
	}
	return releases, err
}

// The ZIP won't include a Git repository (the .git folder) when downloaded.
func RepoZIPDownloadURL(repo string) string {
	return "https://api.github.com/repos/" + repo + "/zipball"
}

// TODO: Zip/tarball extraction
