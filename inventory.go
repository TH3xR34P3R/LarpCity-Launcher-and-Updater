package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"time"
)

type cacheEntry struct {
	SHA256 string
	Size   int64
}
type cacheInventory struct {
	Root, Build, Captured string
	Entries               map[string]cacheEntry
}

func fingerprint(path string) (cacheEntry, error) {
	f, e := os.Open(path)
	if e != nil {
		return cacheEntry{}, e
	}
	defer f.Close()
	h := sha256.New()
	n, e := io.Copy(h, f)
	return cacheEntry{hex.EncodeToString(h.Sum(nil)), n}, e
}
func inventoryDiff(old, new map[string]cacheEntry) (same, changed, added, missing int) {
	for k, v := range new {
		if p, ok := old[k]; !ok {
			added++
		} else if p == v {
			same++
		} else {
			changed++
		}
	}
	for k := range old {
		if _, ok := new[k]; !ok {
			missing++
		}
	}
	return
}
func saveCacheInventory(path string, inv cacheInventory) error {
	b, e := json.MarshalIndent(inv, "", "  ")
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(path), "cache-index-*.tmp")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	return os.Rename(f.Name(), path)
}
func newInventory(root, build string) cacheInventory {
	return cacheInventory{root, build, time.Now().UTC().Format(time.RFC3339), map[string]cacheEntry{}}
}
