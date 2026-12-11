package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestPortablePublishedName(t *testing.T) {
	a, e := portable(release{Assets: []asset{{Name: "DLSS-Nexus-1.3.0-installer.exe"}, {Name: "DLSS-Nexus-1.3.0-win-x64.zip"}, {Name: "SHA256SUMS-1.3.0.txt"}}})
	if e != nil || a.Name != "DLSS-Nexus-1.3.0-win-x64.zip" {
		t.Fatal(a, e)
	}
}
func TestPortableLegacy(t *testing.T) {
	_, e := portable(release{Assets: []asset{{Name: "Nexus-portable.zip"}}})
	if e != nil {
		t.Fatal(e)
	}
}
func TestPortableReject(t *testing.T) {
	_, e := portable(release{Assets: []asset{{Name: "source.zip"}}})
	if e == nil {
		t.Fatal("accepted source")
	}
}

func TestCachedNexus(t *testing.T) {
	d := t.TempDir()
	r := release{Tag_name: "v1"}
	a := asset{Name: "test.zip"}
	if _, ok := cachedNexus(d, r, a); ok {
		t.Fatal("missing cache accepted")
	}
	if err := os.WriteFile(filepath.Join(d, "nexus.exe"), []byte("test"), 0600); err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(nexusRecord{"v1", "test.zip", "hash", "nexus.exe"})
	if err := os.WriteFile(filepath.Join(d, "release.json"), b, 0600); err != nil {
		t.Fatal(err)
	}
	if _, ok := cachedNexus(d, r, a); !ok {
		t.Fatal("cache not reused")
	}
	r.Tag_name = "v2"
	if _, ok := cachedNexus(d, r, a); ok {
		t.Fatal("old version reused")
	}
}
