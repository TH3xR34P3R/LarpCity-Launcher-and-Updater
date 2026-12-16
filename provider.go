package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

type Asset struct {
	ID           int64
	Name, Digest string
	URL          string `json:"browser_download_url"`
	Size         int64
}
type Release struct {
	Tag        string `json:"tag_name"`
	Body       string
	Draft      bool
	Prerelease bool      `json:"prerelease"`
	Published  time.Time `json:"published_at"`
	Assets     []Asset
}
type releaseProvider struct{ Name, API, Notes, AssetPrefix string }

var githubProvider = releaseProvider{"GitHub", "https://api.github.com/repos/larpcity/larp/releases?per_page=30", "https://github.com/larpcity/larp/releases", "https://github.com/larpcity/larp/releases/download/"}
var forgejoProvider = releaseProvider{"Forgejo", "https://git.larpcity.xyz/api/v1/repos/larpcity/larp/releases?limit=30", "https://git.larpcity.xyz/larpcity/larp/releases", "https://git.larpcity.xyz/larpcity/larp/releases/download/"}

const releasePrefix = "larpcity:release:"

// Older launchers recorded a site-specific asset ID for either a FULL or UPDATE ZIP.
func releaseKey(record string, p releaseProvider, catalog []Release) string {
	if strings.HasPrefix(record, releasePrefix) || installedProvider(record) != p.Name {
		return record
	}
	for _, rel := range catalog {
		for _, a := range rel.Assets {
			if p.allows(a) && p.key(a) == record && rel.Tag != "" {
				return releasePrefix + rel.Tag
			}
		}
	}
	return record
}

// Keep the original release and checksum even when only the GitHub ZIP is offline.
func mirrorAsset(tag, name string, get func(string) (*http.Response, error)) (Asset, error) {
	rs, err := readReleases(forgejoProvider, get)
	if err != nil {
		return Asset{}, err
	}
	for _, rel := range rs {
		if rel.Draft || rel.Tag != tag {
			continue
		}
		for _, a := range rel.Assets {
			if a.Name == name && forgejoProvider.allows(a) {
				return a, nil
			}
		}
	}
	return Asset{}, fmt.Errorf("no matching mirror file for %s (%s)", tag, name)
}

func (p releaseProvider) allows(a Asset) bool {
	return a.ID > 0 && strings.HasPrefix(a.URL, p.AssetPrefix)
}
func (p releaseProvider) key(a Asset) string {
	return fmt.Sprintf("larpcity:%s:%d", strings.ToLower(p.Name), a.ID)
}
func readReleases(p releaseProvider, get func(string) (*http.Response, error)) ([]Release, error) {
	r, e := get(p.API)
	if e != nil {
		return nil, e
	}
	defer r.Body.Close()
	var rs []Release
	e = json.NewDecoder(io.LimitReader(r.Body, 16<<20)).Decode(&rs)
	if e != nil {
		return nil, e
	}
	if rs == nil {
		return nil, fmt.Errorf("invalid release list")
	}
	return rs, nil
}
func releaseCatalog(get func(string) (*http.Response, error)) ([]Release, releaseProvider, error) {
	rs, e := readReleases(githubProvider, get)
	if e == nil && len(rs) > 0 {
		return rs, githubProvider, nil
	}
	if e == nil {
		e = fmt.Errorf("empty release list")
	}
	primary := e
	rs, e = readReleases(forgejoProvider, get)
	if e != nil {
		return nil, githubProvider, fmt.Errorf("GitHub: %v; Forgejo: %v", primary, e)
	}
	return rs, forgejoProvider, nil
}

func (p releaseProvider) buildLabel(r Release, a Asset) string {
	name := p.Name
	if p == forgejoProvider {
		name += " mirror"
	}
	return r.Tag + " — " + classify(r.Tag, r.Prerelease) + " — " + name + " — " + a.Name
}
func installedProvider(key string) string {
	switch {
	case strings.HasPrefix(key, "larpcity:github:"):
		return "GitHub"
	case strings.HasPrefix(key, "larpcity:forgejo:"):
		return "Forgejo"
	default:
		return "Unknown"
	}
}

var sha256Pattern = regexp.MustCompile(`(?i)\b[0-9a-f]{64}\b`)

func listedChecksum(body, name string) string {
	for _, line := range strings.Split(body, "\n") {
		if strings.Contains(line, name) {
			if sum := sha256Pattern.FindString(line); sum != "" {
				return strings.ToLower(sum)
			}
		}
	}
	return ""
}

func (p releaseProvider) checksum(rel Release, a Asset, get func(string) (*http.Response, error)) (string, error) {
	digest := strings.TrimPrefix(strings.ToLower(a.Digest), "sha256:")
	if len(digest) == 64 && sha256Pattern.MatchString(digest) {
		return digest, nil
	}
	if sum := listedChecksum(rel.Body, a.Name); sum != "" {
		return sum, nil
	}
	for _, file := range rel.Assets {
		if !strings.EqualFold(file.Name, "SHA256SUMS.txt") || !p.allows(file) {
			continue
		}
		r, err := get(file.URL)
		if err != nil {
			return "", fmt.Errorf("download checksums: %w", err)
		}
		defer r.Body.Close()
		data, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			return "", err
		}
		for _, line := range strings.Split(string(data), "\n") {
			parts := strings.Fields(line)
			if len(parts) == 2 && strings.TrimPrefix(parts[1], "*") == a.Name && len(parts[0]) == 64 && sha256Pattern.MatchString(parts[0]) {
				return strings.ToLower(parts[0]), nil
			}
		}
		break
	}
	return "", fmt.Errorf("No published SHA-256; update refused")
}
