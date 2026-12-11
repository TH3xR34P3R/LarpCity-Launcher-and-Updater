package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCacheProgress(t *testing.T) {
	p := beginCacheProgress(false)
	defer endCacheProgress(p)
	p.discovery(2, 10)
	s, _, _ := cacheDisplay()
	if !strings.Contains(s, "Discovering") {
		t.Fatal(s)
	}
	p.ready(2, 10)
	p.advance(1, 5, 0, 0)
	_, n, _ := cacheDisplay()
	if n != 50 {
		t.Fatal(n)
	}
	f := filepath.Join(t.TempDir(), "a")
	os.WriteFile(f, []byte("hello"), 0600)
	p.cancel.Store(true)
	if _, e := fingerprintProgress(f, p); e != errCacheCancelled {
		t.Fatal(e)
	}
}

func TestAdaptiveTaskButton(t *testing.T) {
	if s, b := taskButtonState(false, ""); s != "No active task" || b {
		t.Fatal(s, b)
	}
	if s, b := taskButtonState(true, "DLSS Nexus download"); s != "Downloading..." || b {
		t.Fatal(s, b)
	}
	p := beginCacheProgress(false)
	defer endCacheProgress(p)
	if s, b := taskButtonState(true, ""); s != "Cancel indexing" || !b {
		t.Fatal(s, b)
	}
	p.cancel.Store(true)
	if s, b := taskButtonState(true, ""); s != "Cancelling..." || b {
		t.Fatal(s, b)
	}
}
