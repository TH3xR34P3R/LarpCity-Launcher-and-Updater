package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

var cacheMode = "intelligent"
var cacheButton uintptr
var cacheRequest chan bool

func cacheLabel() string {
	return "Shader cleanup: " + map[string]string{"intelligent": "Intelligent (preserve + index)", "ask": "Ask", "off": "Off", "auto": "After every install", "manual": "Manual build installs"}[cacheMode]
}
func cachePaths(root string) []string {
	return []string{filepath.Join(root, "cache", "shaders"), filepath.Join(root, "cache", "pipelines")}
}
func cacheWork(root string, clean bool) string {
	if !clean {
		return indexCache(root)
	}
	return runCache(root, true)
}
func afterCache(root, mode string, manual bool) {
	if mode == "intelligent" {
		logf("Post-install %s", indexCache(root))
		return
	}
	if mode == "off" || (mode == "manual" && !manual) {
		return
	}
	if mode == "ask" {
		c := make(chan bool, 1)
		mu.Lock()
		cacheRequest = c
		mu.Unlock()
		if !<-c {
			return
		}
	}
	logf("Shader cleanup: %s", cacheWork(root, true))
}
func cacheAction(clean bool) {
	mu.Lock()
	if busy || choosing || launchActive {
		mu.Unlock()
		return
	}
	busy = true
	operation = "Standalone cache task"
	root := dest
	mu.Unlock()
	if clean && themedMessage(hwnd, ptr("Remove files in Larp cache/shaders and cache/pipelines? The next launch may stutter while rebuilding. Saves and global caches are not touched."), ptr("Shader cache cleanup"), 0x34) != 6 {
		mu.Lock()
		busy = false
		mu.Unlock()
		return
	}
	go func() {
		if clean {
			logf("Shader cache: %s", cacheWork(root, true))
		} else {
			logf("Shader cache: %s", indexCache(root))
		}
		mu.Lock()
		busy = false
		mu.Unlock()
	}()
}

// Inventory is observational only: a file hash is not an engine compatibility key.
func indexCache(root string) string { return runCache(root, false) }
func runCache(root string, clean bool) string {
	if !filepath.IsAbs(root) {
		return "Select an installation first."
	}
	if i, e := os.Stat(filepath.Join(root, "bin", "larp.exe")); e != nil || !i.Mode().IsRegular() {
		return "Installation lacks bin/larp.exe."
	}
	if e := running(); e != nil {
		return e.Error()
	}
	root = filepath.Clean(root)
	build, _ := os.ReadFile(versionFile(root))
	inv := newInventory(root, string(build))
	op := beginCacheProgress(clean)
	defer endCacheProgress(op)
	type entry struct {
		path, rel string
		info      os.FileInfo
	}
	var entries []entry
	var total int64
	for _, p := range cachePaths(root) {
		rel, _ := filepath.Rel(root, p)
		if e := safe(root, rel); e != nil {
			return e.Error()
		}
		e := filepath.Walk(p, func(q string, i os.FileInfo, e error) error {
			if op.cancel.Load() {
				return errCacheCancelled
			}
			if e != nil {
				if q == p && os.IsNotExist(e) {
					return nil
				}
				return e
			}
			r, _ := filepath.Rel(root, q)
			if e := safe(root, r); e != nil {
				return e
			}
			if i.IsDir() {
				return nil
			}
			if !i.Mode().IsRegular() {
				return fmt.Errorf("Nonregular cache entry: %s", q)
			}
			entries = append(entries, entry{q, r, i})
			total += i.Size()
			op.discovery(len(entries), total)
			return nil
		})
		if e != nil {
			return "Cache discovery stopped; no files removed or index replaced: " + e.Error()
		}
	}
	op.ready(len(entries), total)
	removed, failed, done := 0, 0, 0
	var lock sync.Mutex
	var guard sync.Mutex
	var last time.Time
	var guardErr error
	check := func() error {
		guard.Lock()
		defer guard.Unlock()
		if time.Since(last) >= 250*time.Millisecond {
			guardErr = running()
			last = time.Now()
		}
		return guardErr
	}
	var first error
	jobs := make(chan entry, 16)
	workers := 4
	if runtime.NumCPU() < workers {
		workers = runtime.NumCPU()
	}
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			buf := make([]byte, 256*1024)
			for v := range jobs {
				lock.Lock()
				stop := first != nil
				lock.Unlock()
				if stop || op.cancel.Load() {
					continue
				}
				e := check()
				if e == nil {
					e = safe(root, v.rel)
				}
				if e == nil {
					var now os.FileInfo
					now, e = os.Stat(v.path)
					if e == nil && (!now.Mode().IsRegular() || now.Size() != v.info.Size() || !now.ModTime().Equal(v.info.ModTime())) {
						e = fmt.Errorf("cache changed: %s", v.path)
					}
				}
				var f cacheEntry
				deleted := false
				skip := false
				if e == nil && !op.cancel.Load() {
					if clean {
						if er := os.Remove(v.path); er != nil {
							skip = true
							logf("Cache file skipped: %s: %v", v.path, er)
						} else {
							deleted = true
						}
					} else {
						f, e = fingerprintBuffered(v.path, op, buf)
						if e == nil {
							after, er := os.Stat(v.path)
							if er != nil || after.Size() != v.info.Size() || !after.ModTime().Equal(v.info.ModTime()) || f.Size != v.info.Size() {
								e = fmt.Errorf("cache changed: %s", v.path)
							}
						}
					}
				}
				lock.Lock()
				if e != nil {
					if first == nil {
						first = e
					}
				} else if !op.cancel.Load() || deleted || skip {
					if deleted {
						removed++
					}
					if skip {
						failed++
					}
					if !clean {
						inv.Entries[v.rel] = f
					}
					done++
					op.current(v.rel)
					op.advance(done, v.info.Size(), removed, failed)
				}
				lock.Unlock()
			}
		}()
	}
	for _, v := range entries {
		if op.cancel.Load() {
			break
		}
		lock.Lock()
		stop := first != nil
		lock.Unlock()
		if stop {
			break
		}
		jobs <- v
	}
	close(jobs)
	wg.Wait()
	if first != nil {
		return fmt.Sprintf("Cache stopped: %d processed, %d removed; previous index retained: %v", done, removed, first)
	}
	if op.cancel.Load() {
		return fmt.Sprintf("Cache cancelled: %d removed, %d errors; previous index retained.", removed, failed)
	}
	if clean {
		return fmt.Sprintf("Cache cleanup: %d files processed, %d removed, %d skipped/errors.", len(entries), removed, failed)
	}
	if e := running(); e != nil {
		return e.Error()
	}
	key := sha256.Sum256([]byte(strings.ToLower(root)))
	path := filepath.Join(home, fmt.Sprintf("shader-index-%x.json", key[:12]))
	var old cacheInventory
	b, e := os.ReadFile(path)
	if e == nil {
		if e = json.Unmarshal(b, &old); e != nil {
			return "Previous index unreadable: " + e.Error()
		}
	} else if !os.IsNotExist(e) {
		return e.Error()
	}
	same, changed, added, missing := inventoryDiff(old.Entries, inv.Entries)
	if e := saveCacheInventory(path, inv); e != nil {
		return "Index write failed: " + e.Error()
	}
	return fmt.Sprintf("Cache index: %d entries; %d unchanged, %d changed, %d new, %d missing. No files removed. Index: %s", len(inv.Entries), same, changed, added, missing, path)
}
