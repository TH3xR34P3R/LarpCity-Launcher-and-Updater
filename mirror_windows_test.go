package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

func TestLiveMirror(t *testing.T) {
	if os.Getenv("LARP_TEST_LIVE_MIRROR") != "1" {
		t.Skip("opt-in network test")
	}
	rs, p, err := releaseCatalog(func(url string) (*http.Response, error) {
		if url == githubProvider.API {
			return nil, fmt.Errorf("simulated GitHub outage")
		}
		return get(url)
	})
	if err != nil || p != forgejoProvider {
		t.Fatal(err)
	}
	for _, rel := range rs {
		if rel.Draft || !accepts("rc", rel.Tag, rel.Prerelease) {
			continue
		}
		for _, a := range rel.Assets {
			if !p.allows(a) || !strings.HasSuffix(strings.ToLower(a.Name), "windows-update.zip") {
				continue
			}
			sum, err := p.checksum(rel, a, get)
			if err != nil {
				t.Fatal(err)
			}
			r, err := get(a.URL)
			if err != nil {
				t.Fatal(err)
			}
			defer r.Body.Close()
			data, err := io.ReadAll(io.LimitReader(r.Body, 128<<20))
			if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != sum {
				t.Fatal("checksum failed", err, len(data))
			}
			z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
			if err != nil {
				t.Fatal(err)
			}
			for _, f := range z.File {
				if strings.EqualFold(strings.ReplaceAll(f.Name, "\\", "/"), "larp/bin/larp.exe") {
					t.Log(a.Name, len(data), sum)
					return
				}
			}
			t.Fatal("missing game executable")
		}
	}
	t.Fatal("no RC channel update")
}
