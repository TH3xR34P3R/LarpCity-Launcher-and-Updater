package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestProviders(t *testing.T) {
	for _, fail := range []bool{false, true} {
		calls := 0
		rs, p, e := releaseCatalog(func(u string) (*http.Response, error) {
			calls++
			if fail && u == githubProvider.API {
				return nil, fmt.Errorf("offline")
			}
			return &http.Response{Body: io.NopCloser(strings.NewReader(`[{"tag_name":"v1.0"}]`))}, nil
		})
		if e != nil || len(rs) != 1 || calls != map[bool]int{false: 1, true: 2}[fail] || (p == forgejoProvider) != fail {
			t.Fatal(rs, p, e, calls)
		}
	}
	a := Asset{ID: 1, URL: githubProvider.AssetPrefix + "v1/file.zip"}
	if !githubProvider.allows(a) || forgejoProvider.allows(a) || githubProvider.key(a) == forgejoProvider.key(a) {
		t.Fatal("provider isolation")
	}
}

func TestProviderLabels(t *testing.T) {
	r := Release{Tag: "v1.0"}
	a := Asset{Name: "windows-full.zip"}
	if !strings.Contains(githubProvider.buildLabel(r, a), "— GitHub —") || !strings.Contains(forgejoProvider.buildLabel(r, a), "Forgejo mirror") {
		t.Fatal("missing provider labels")
	}
	for k, v := range map[string]string{"larpcity:github:1": "GitHub", "larpcity:forgejo:1": "Forgejo", "123": "Unknown"} {
		if installedProvider(k) != v {
			t.Fatal(k)
		}
	}
}

func TestSharedReleaseKey(t *testing.T) {
	key := releasePrefix + "v1.4-rc.1"
	for i, p := range []releaseProvider{githubProvider, forgejoProvider} {
		a := Asset{ID: int64(42 + i), URL: p.AssetPrefix + "v1.4-rc.1/windows-FULL.zip"}
		rs := []Release{{Tag: "v1.4-rc.1", Assets: []Asset{a}}}
		if releaseKey(p.key(a), p, rs) != key || releaseKey(key, p, rs) != key {
			t.Fatal(p.Name)
		}
		if releaseKey(p.key(a), p, nil) == key {
			t.Fatal("inferred tag without metadata")
		}
	}
}

func TestMirrorExactFile(t *testing.T) {
	get := func(string) (*http.Response, error) {
		return &http.Response{Body: io.NopCloser(strings.NewReader(`[{"tag_name":"v1","assets":[{"id":7,"name":"a.zip","browser_download_url":"` + forgejoProvider.AssetPrefix + `v1/a.zip"}]}]`))}, nil
	}
	if _, err := mirrorAsset("v1", "a.zip", get); err != nil {
		t.Fatal(err)
	}
	if _, err := mirrorAsset("v2", "a.zip", get); err == nil {
		t.Fatal("wrong tag")
	}
	if _, err := mirrorAsset("v1", "b.zip", get); err == nil {
		t.Fatal("wrong file")
	}
}
func TestMirrorManifest(t *testing.T) {
	p := forgejoProvider
	sum := strings.Repeat("ab", 32)
	a := Asset{ID: 1, Name: "windows-UPDATE.zip", URL: p.AssetPrefix + "v1/windows-UPDATE.zip"}
	file := Asset{ID: 2, Name: "SHA256SUMS.txt", URL: p.AssetPrefix + "v1/SHA256SUMS.txt"}
	rel := Release{Assets: []Asset{a, file}}
	get := func(url string) (*http.Response, error) {
		if url != file.URL {
			t.Fatal(url)
		}
		return &http.Response{Body: io.NopCloser(strings.NewReader(sum + "  " + a.Name + "\n"))}, nil
	}
	if got, err := p.checksum(rel, a, get); err != nil || got != sum {
		t.Fatal(got, err)
	}
	rel.Assets[1].URL = githubProvider.AssetPrefix + "v1/SHA256SUMS.txt"
	if _, err := p.checksum(rel, a, get); err == nil {
		t.Fatal("accepted foreign manifest")
	}
}
