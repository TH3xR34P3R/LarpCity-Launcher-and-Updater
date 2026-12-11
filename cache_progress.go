package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

var errCacheCancelled = errors.New("cancelled")
var progressMu sync.Mutex
var activeCache *cacheProgress
var progressLabel, progressBar, cancelButton uintptr

type cacheProgress struct {
	cancel                        atomic.Bool
	start                         time.Time
	clean, scanning               bool
	count, total, removed, failed int
	bytes, size, partial          int64
	file                          string
}

func beginCacheProgress(clean bool) *cacheProgress {
	p := &cacheProgress{start: time.Now(), clean: clean, scanning: true}
	progressMu.Lock()
	activeCache = p
	progressMu.Unlock()
	return p
}
func endCacheProgress(p *cacheProgress) {
	progressMu.Lock()
	if activeCache == p {
		activeCache = nil
	}
	progressMu.Unlock()
}
func (p *cacheProgress) discovery(n int, b int64) {
	progressMu.Lock()
	p.total = n
	p.size = b
	progressMu.Unlock()
}
func (p *cacheProgress) ready(n int, b int64) {
	progressMu.Lock()
	p.scanning = false
	p.start = time.Now()
	p.total = n
	p.size = b
	progressMu.Unlock()
}
func (p *cacheProgress) current(f string) {
	progressMu.Lock()
	p.file = f
	p.partial = 0
	progressMu.Unlock()
}
func (p *cacheProgress) advance(n int, b int64, r, f int) {
	progressMu.Lock()
	p.count = n
	p.bytes += b
	p.partial = 0
	p.removed = r
	p.failed = f
	progressMu.Unlock()
}
func fingerprintProgress(path string, p *cacheProgress) (cacheEntry, error) {
	return fingerprintBuffered(path, p, make([]byte, 256*1024))
}
func fingerprintBuffered(path string, p *cacheProgress, buf []byte) (cacheEntry, error) {
	f, e := os.Open(path)
	if e != nil {
		return cacheEntry{}, e
	}
	defer f.Close()
	h := sha256.New()

	var n int64
	for {
		if p.cancel.Load() {
			return cacheEntry{}, errCacheCancelled
		}
		k, e := f.Read(buf)
		if k > 0 {
			h.Write(buf[:k])
			n += int64(k)

		}
		if e == io.EOF {
			break
		}
		if e != nil {
			return cacheEntry{}, e
		}
	}
	return cacheEntry{hex.EncodeToString(h.Sum(nil)), n}, nil
}
func cacheDisplay() (string, int, bool) {
	progressMu.Lock()
	defer progressMu.Unlock()
	p := activeCache
	if p == nil {
		return "Task progress: idle (see log for last result)", 0, false
	}
	elapsed := time.Since(p.start)
	if p.scanning {
		return fmt.Sprintf("Discovering cache files... %d files | %.1f MiB | %s", p.total, float64(p.size)/1048576, elapsed.Round(time.Second)), 0, true
	}
	pct := 100
	if p.total > 0 {
		pct = 100 * p.count / p.total
	}
	b := p.bytes + p.partial

	if pct > 100 {
		pct = 100
	}
	eta := "estimating"
	if pct > 0 {
		eta = (elapsed * time.Duration(100-pct) / time.Duration(pct)).Round(time.Second).String()
	}
	verb := "Indexing"
	if p.clean {
		verb = "Cleaning"
	}
	if p.cancel.Load() {
		verb = "Cancelling"
	}
	return fmt.Sprintf("%s %d%% | %d/%d files | %.1f/%.1f MiB | %.1f MiB/s\nElapsed %s | ETA %s | Removed %d | Errors %d\n%s", verb, pct, p.count, p.total, float64(b)/1048576, float64(p.size)/1048576, float64(b)/1048576/elapsed.Seconds(), elapsed.Round(time.Second), eta, p.removed, p.failed, p.file), pct, true
}

// GUI-thread-only percentage for the owner-drawn progress track.
var taskPercent int

func taskButtonState(busy bool, operation string) (string, bool) {
	progressMu.Lock()
	defer progressMu.Unlock()
	if p := activeCache; p != nil {
		if p.cancel.Load() {
			return "Cancelling...", false
		}
		if p.clean {
			return "Cancel cleaning", true
		}
		return "Cancel indexing", true
	}
	if !busy {
		return "No active task", false
	}
	switch operation {
	case "DLSS Nexus download", "Downloading update":
		return "Downloading...", false
	case "Backing up saves", "Backing up installation files":
		return "Backing up...", false
	case "Restoring saves":
		return "Restoring...", false
	case "Extracting update":
		return "Extracting...", false
	case "Installing build (including rollback if needed)":
		return "Installing...", false
	default:
		return "Task in progress", false
	}
}
