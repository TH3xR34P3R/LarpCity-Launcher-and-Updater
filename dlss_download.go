package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type asset struct {
	Name                 string
	Browser_download_url string
	Digest               string
	Size                 int64
}
type release struct {
	Tag_name string
	Assets   []asset
}

var nexusClient = &http.Client{Timeout: 15 * time.Minute, CheckRedirect: func(r *http.Request, via []*http.Request) error {
	if r.URL.Scheme != "https" || len(via) > 8 {
		return fmt.Errorf("unsafe redirect")
	}
	return nil
}}

func fetch(url string) (*http.Response, error) {
	r, e := http.NewRequest("GET", url, nil)
	if e != nil {
		return nil, e
	}
	r.Header.Set("User-Agent", "LarpDLSSSwapper/1.3.1")
	s, e := nexusClient.Do(r)
	if e != nil {
		return nil, e
	}
	if s.StatusCode != 200 {
		s.Body.Close()
		return nil, fmt.Errorf("HTTP %d", s.StatusCode)
	}
	return s, nil
}
func portable(r release) (asset, error) {
	var a asset
	for _, v := range r.Assets {
		n := strings.ToLower(v.Name)
		if strings.HasSuffix(n, ".zip") && (strings.Contains(n, "portable") || (strings.HasPrefix(n, "dlss-nexus-") && strings.HasSuffix(n, "-win-x64.zip"))) {
			if a.Name != "" {
				return a, fmt.Errorf("ambiguous portable assets")
			}
			a = v
		}
	}
	if a.Name == "" {
		names := []string{}
		for _, v := range r.Assets {
			names = append(names, v.Name)
		}
		return a, fmt.Errorf("no supported portable ZIP in release %s; assets: %s", r.Tag_name, strings.Join(names, ", "))
	}
	return a, nil
}

type nexusRecord struct{ Tag, Asset, Digest, Exe string }

func cachedNexus(dir string, r release, a asset) (string, bool) {
	b, err := os.ReadFile(filepath.Join(dir, "release.json"))
	if err != nil {
		return "", false
	}
	var m nexusRecord
	if json.Unmarshal(b, &m) != nil || m.Tag != r.Tag_name || m.Asset != a.Name || (a.Digest != "" && !strings.EqualFold(strings.TrimPrefix(a.Digest, "sha256:"), m.Digest)) || !filepath.IsLocal(m.Exe) {
		return "", false
	}
	p := filepath.Join(dir, m.Exe)
	st, err := os.Lstat(p)
	return p, err == nil && st.Mode().IsRegular()
}

func downloadNexus(base string) (string, bool, error) {
	s, e := fetch("https://api.github.com/repos/daemosofchaos/dlss-nexus/releases/latest")
	if e != nil {
		return "", false, e
	}
	var r release
	e = json.NewDecoder(io.LimitReader(s.Body, 4<<20)).Decode(&r)
	s.Body.Close()
	if e != nil {
		return "", false, e
	}
	a, e := portable(r)
	if e != nil {
		return "", false, e
	}
	if !strings.HasPrefix(a.Browser_download_url, "https://github.com/daemosofchaos/dlss-nexus/releases/download/") {
		return "", false, fmt.Errorf("unexpected asset URL")
	}
	current := filepath.Join(base, "current")
	if p, ok := cachedNexus(current, r, a); ok {
		return p, false, nil
	}
	want := strings.TrimPrefix(a.Digest, "sha256:")
	if len(want) != 64 {
		for _, v := range r.Assets {
			if strings.Contains(strings.ToLower(v.Name), "sha256") && strings.HasSuffix(strings.ToLower(v.Name), ".txt") && strings.HasPrefix(v.Browser_download_url, "https://github.com/daemosofchaos/dlss-nexus/releases/download/") {
				q, err := fetch(v.Browser_download_url)
				if err != nil {
					return "", false, err
				}
				b, err := io.ReadAll(io.LimitReader(q.Body, 1<<20))
				q.Body.Close()
				if err != nil {
					return "", false, err
				}
				for _, l := range strings.Split(string(b), "\n") {
					f := strings.Fields(l)
					if len(f) == 2 && strings.TrimPrefix(f[1], "*") == a.Name {
						want = f[0]
					}
				}
			}
		}
	}
	if len(want) != 64 {
		return "", false, fmt.Errorf("no published SHA256; refusing download")
	}
	if e = os.MkdirAll(base, 0700); e != nil {
		return "", false, e
	}
	dir, e := os.MkdirTemp(base, "staging-")
	if e != nil {
		return "", false, e
	}
	ok := false
	defer func() {
		if !ok {
			os.RemoveAll(dir)
		}
	}()
	p := filepath.Join(dir, "package.zip")
	f, e := os.Create(p)
	if e != nil {
		return "", false, e
	}
	s, e = fetch(a.Browser_download_url)
	if e != nil {
		f.Close()
		return "", false, e
	}
	h := sha256.New()
	n, e := io.Copy(io.MultiWriter(f, h), io.LimitReader(s.Body, 2<<30))
	s.Body.Close()
	ce := f.Close()
	if e != nil {
		return "", false, e
	}
	if ce != nil {
		return "", false, ce
	}
	if n != a.Size || !strings.EqualFold(fmt.Sprintf("%x", h.Sum(nil)), want) {
		return "", false, fmt.Errorf("archive size/hash mismatch")
	}
	exe, e := extractNexus(p, filepath.Join(dir, "app"))
	if e != nil {
		return "", false, e
	}
	rel, e := filepath.Rel(dir, exe)
	if e != nil {
		return "", false, e
	}
	b, e := json.Marshal(nexusRecord{r.Tag_name, a.Name, want, rel})
	if e != nil {
		return "", false, e
	}
	if e = os.WriteFile(filepath.Join(dir, "release.json"), b, 0600); e != nil {
		return "", false, e
	}
	old := filepath.Join(base, "previous-pending")
	if _, e = os.Lstat(old); !os.IsNotExist(e) {
		return "", false, fmt.Errorf("previous-pending exists; review it before updating")
	}
	hadOld := false
	if _, e = os.Lstat(current); e == nil {
		if _, e = os.ReadFile(filepath.Join(current, "release.json")); e != nil {
			return "", false, fmt.Errorf("unrecognised current folder; review manually")
		}
		if e = os.Rename(current, old); e != nil {
			return "", false, e
		}
		hadOld = true
	} else if !os.IsNotExist(e) {
		return "", false, e
	}
	if e = os.Rename(dir, current); e != nil {
		if hadOld {
			if re := os.Rename(old, current); re != nil {
				return "", false, fmt.Errorf("install failed: %v; rollback failed: %v", e, re)
			}
		}
		return "", false, e
	}
	ok = true
	if hadOld {
		if e = os.RemoveAll(old); e != nil {
			return "", false, fmt.Errorf("new version installed; previous-pending cleanup failed: %v", e)
		}
	}
	return filepath.Join(current, rel), true, nil
}
func extractNexus(p, dir string) (string, error) {
	z, e := zip.OpenReader(p)
	if e != nil {
		return "", e
	}
	defer z.Close()
	var exe string
	var total uint64
	for _, f := range z.File {
		n := strings.ReplaceAll(f.Name, "\\", "/")
		if strings.Contains(n, ":") || strings.HasPrefix(n, "/") {
			return "", fmt.Errorf("unsafe archive path")
		}
		for _, part := range strings.Split(n, "/") {
			if part == ".." {
				return "", fmt.Errorf("unsafe archive path")
			}
		}
		if f.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("symlink rejected")
		}
		dst := filepath.Join(dir, filepath.FromSlash(n))
		if f.FileInfo().IsDir() {
			continue
		}
		if f.UncompressedSize64 > 2<<30-total {
			return "", fmt.Errorf("archive too large")
		}
		total += f.UncompressedSize64
		if e = os.MkdirAll(filepath.Dir(dst), 0700); e != nil {
			return "", e
		}
		in, e := f.Open()
		if e != nil {
			return "", e
		}
		out, e := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			in.Close()
			return "", e
		}
		count, e := io.Copy(out, io.LimitReader(in, int64(f.UncompressedSize64)+1))
		in.Close()
		ce := out.Close()
		if e != nil || ce != nil || uint64(count) != f.UncompressedSize64 {
			return "", fmt.Errorf("extract failed: %s", n)
		}
		name := strings.ToLower(filepath.Base(dst))
		if name == "dlss-nexus.exe" || name == "dlssnexus.exe" {
			if exe != "" {
				return "", fmt.Errorf("multiple Nexus executables")
			}
			exe = dst
		}
	}
	if exe == "" {
		return "", fmt.Errorf("Nexus executable not found")
	}
	return exe, nil
}
