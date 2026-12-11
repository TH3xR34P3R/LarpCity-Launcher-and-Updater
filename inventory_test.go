package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestInventory(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "a")
	os.WriteFile(p, []byte("abc"), 0600)
	a, e := fingerprint(p)
	if e != nil || a.Size != 3 {
		t.Fatal(a, e)
	}
	old := map[string]cacheEntry{"same": a, "changed": a, "gone": a}
	b := a
	b.Size = 4
	n := map[string]cacheEntry{"same": a, "changed": b, "new": a}
	s, c, x, m := inventoryDiff(old, n)
	if s != 1 || c != 1 || x != 1 || m != 1 {
		t.Fatal(s, c, x, m)
	}
	i := newInventory(d, "build")
	i.Entries = n
	path := filepath.Join(d, "index.json")
	for j := 0; j < 2; j++ {
		if e := saveCacheInventory(path, i); e != nil {
			t.Fatal(e)
		}
	}
	raw, _ := os.ReadFile(path)
	var out cacheInventory
	if json.Unmarshal(raw, &out) != nil || len(out.Entries) != 3 {
		t.Fatal(string(raw))
	}
}
