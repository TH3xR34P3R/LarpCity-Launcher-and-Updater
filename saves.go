package main

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

// Copy only regular files and directories, refusing links and junctions.
func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		rel, e := filepath.Rel(src, p)
		if e != nil {
			return e
		}
		if e = safe(src, rel); e != nil {
			return e
		}
		out := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(out, 0700)
		}
		i, e := d.Info()
		if e != nil {
			return e
		}
		if !i.Mode().IsRegular() {
			return fmt.Errorf("Nonregular save file: %s", p)
		}
		return copyfile(p, out)
	})
}
func within(root, p string) bool {
	r, e := filepath.Rel(root, p)
	return e == nil && r != ".." && !strings.HasPrefix(r, ".."+string(filepath.Separator))
}
func saveRoot(target, backup string) (string, error) {
	if within(filepath.Join(target, "data"), backup) {
		return "", fmt.Errorf("Backup folder must be outside Larp data")
	}
	root := filepath.Join(backup, "SaveBackups")
	if e := safe(backup, "SaveBackups"); e != nil {
		return "", e
	}
	return root, os.MkdirAll(root, 0700)
}
func profiles(target string) ([]string, error) {
	data := filepath.Join(target, "data")
	if e := safe(target, "data"); e != nil {
		return nil, e
	}
	ds, e := os.ReadDir(data)
	if e != nil {
		return nil, e
	}
	var out []string
	for _, d := range ds {
		if !d.IsDir() {
			continue
		}
		p := filepath.Join(d.Name(), "saves")
		if er := safe(data, p); er != nil {
			return nil, fmt.Errorf("Cannot inspect profile %s: %w", d.Name(), er)
		}
		i, e := os.Stat(filepath.Join(data, p))
		if e == nil && i.IsDir() {
			out = append(out, d.Name())
		} else if e != nil && !os.IsNotExist(e) {
			return nil, e
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("No profile saves folders found in %s", data)
	}
	return out, nil
}

type saveStamp struct {
	Size     int64
	Modified int64
	Mode     os.FileMode
}

func saveInventory(target string) (map[string]saveStamp, []string, error) {
	ps, e := profiles(target)
	if e != nil {
		return nil, nil, e
	}
	m := map[string]saveStamp{}
	for _, p := range ps {
		root := filepath.Join(target, "data", p, "saves")
		e = filepath.WalkDir(root, func(path string, d os.DirEntry, e error) error {
			if e != nil {
				return e
			}
			rel, e := filepath.Rel(root, path)
			if e != nil {
				return e
			}
			if e = safe(root, rel); e != nil {
				return e
			}
			i, e := d.Info()
			if e != nil {
				return e
			}
			if !i.IsDir() && !i.Mode().IsRegular() {
				return fmt.Errorf("Nonregular save file: %s", path)
			}
			m[filepath.Join(p, rel)] = saveStamp{i.Size(), i.ModTime().UnixNano(), i.Mode()}
			return nil
		})
		if e != nil {
			return nil, nil, e
		}
	}
	return m, ps, nil
}
func snapshot(target, root string) (string, error) {
	var last error
	for attempt := 1; attempt <= 3; attempt++ {
		out, e := snapshotOnce(target, root)
		if e == nil {
			return out, nil
		}
		last = e
		logf("Save backup attempt %d: %v", attempt, e)
		if attempt < 3 {
			time.Sleep(time.Second)
		}
	}
	return "", last
}
func snapshotOnce(target, root string) (string, error) {
	before, ps, e := saveInventory(target)
	if e != nil {
		return "", e
	}
	tmp, e := os.MkdirTemp(root, ".partial-")
	if e != nil {
		return "", e
	}
	defer os.RemoveAll(tmp)
	for _, p := range ps {
		logf("Backing up saves: %s", p)
		if e = copyTree(filepath.Join(target, "data", p, "saves"), filepath.Join(tmp, p, "saves")); e != nil {
			return "", e
		}
	}
	after, _, e := saveInventory(target)
	if e != nil {
		return "", e
	}
	if !reflect.DeepEqual(before, after) {
		return "", fmt.Errorf("Save files changed during backup; retry when saving finishes")
	}
	if e = os.WriteFile(filepath.Join(tmp, "complete.txt"), []byte("Larp saves v1"), 0600); e != nil {
		return "", e
	}
	out := filepath.Join(root, "saves-"+time.Now().Format("20060102-150405.000000000"))
	return out, os.Rename(tmp, out)
}
func chooseSnapshot(root string) string {
	var display, path [260]uint16
	bi := browseInfo{Owner: hwnd, Display: uintptr(unsafe.Pointer(&display[0])), Title: ptr("Select a timestamped saves backup folder inside SaveBackups"), Flags: 0x41}
	pidl, _, _ := shell.NewProc("SHBrowseForFolderW").Call(uintptr(unsafe.Pointer(&bi)))
	if pidl == 0 {
		return ""
	}
	defer ole.NewProc("CoTaskMemFree").Call(pidl)
	ok, _, _ := shell.NewProc("SHGetPathFromIDListW").Call(pidl, uintptr(unsafe.Pointer(&path[0])))
	if ok == 0 {
		return ""
	}
	return filepath.Clean(syscall.UTF16ToString(path[:]))
}
func restoreSaves(target, root, src string) error {
	if !strings.EqualFold(filepath.Dir(src), root) || !strings.HasPrefix(filepath.Base(src), "saves-") {
		return fmt.Errorf("Select a timestamped backup directly inside %s", root)
	}
	if e := safe(root, filepath.Base(src)); e != nil {
		return e
	}
	if e := safe(src, "complete.txt"); e != nil {
		return e
	}
	b, e := os.ReadFile(filepath.Join(src, "complete.txt"))
	if e != nil || string(b) != "Larp saves v1" {
		return fmt.Errorf("Incomplete or invalid save backup")
	}
	ds, e := os.ReadDir(src)
	if e != nil {
		return e
	}
	type item struct {
		live, stage, old string
		existed          bool
	}
	var items []item
	data := filepath.Join(target, "data")
	if e = safe(target, "data"); e != nil {
		return e
	}
	if e = os.MkdirAll(data, 0700); e != nil {
		return e
	}
	temp, e := os.MkdirTemp(data, ".restore-")
	if e != nil {
		return e
	}
	cleanup := true
	defer func() {
		if cleanup {
			os.RemoveAll(temp)
		}
	}()
	for _, d := range ds {
		if d.Name() == "complete.txt" {
			continue
		}
		if !d.IsDir() {
			return fmt.Errorf("Invalid backup entry")
		}
		p := d.Name()
		rel := filepath.Join(p, "saves")
		if e = safe(data, rel); e != nil {
			return e
		}
		if e = safe(src, rel); e != nil {
			return e
		}
		live := filepath.Join(data, rel)
		stage := filepath.Join(temp, "new", p)
		old := filepath.Join(temp, "old", p)
		if e = copyTree(filepath.Join(src, rel), stage); e != nil {
			return e
		}
		i, er := os.Stat(live)
		exists := er == nil
		if exists && !i.IsDir() {
			return fmt.Errorf("Save path is not a folder")
		}
		if er != nil && !os.IsNotExist(er) {
			return er
		}
		items = append(items, item{live, stage, old, exists})
	}
	if len(items) == 0 {
		return fmt.Errorf("Backup has no profiles")
	}
	if e = running(); e != nil {
		return e
	}
	// Keep a durable pre-restore snapshot when current saves exist.
	if _, er := profiles(target); er == nil {
		if _, e = snapshot(target, root); e != nil {
			return e
		}
	}
	if e = running(); e != nil {
		return e
	}
	var done []item
	rollback := func() {
		for j := len(done) - 1; j >= 0; j-- {
			v := done[j]
			if er := os.Rename(v.live, v.stage); er != nil {
				cleanup = false
				continue
			}
			if v.existed {
				if er := os.Rename(v.old, v.live); er != nil {
					cleanup = false
				}
			}
		}
	}
	for _, v := range items {
		if e = os.MkdirAll(filepath.Dir(v.live), 0700); e != nil {
			rollback()
			return e
		}
		if v.existed {
			if e = os.MkdirAll(filepath.Dir(v.old), 0700); e != nil {
				rollback()
				return e
			}
			if e = os.Rename(v.live, v.old); e != nil {
				rollback()
				return e
			}
		}
		if e = os.Rename(v.stage, v.live); e != nil {
			if v.existed {
				if er := os.Rename(v.old, v.live); er != nil {
					cleanup = false
				}
			}
			rollback()
			if !cleanup {
				return fmt.Errorf("Restore failed; recovery files retained at %s: %w", temp, e)
			}
			return e
		}
		done = append(done, v)
	}
	return nil
}
func saveResult(message string, failed bool) {
	logf("%s", message)
	mu.Lock()
	saveMessage = message
	saveFailed = failed
	mu.Unlock()
	call("PostMessageW", hwnd, 0x8002, 0, 0)
}

var saveMessage string
var saveFailed bool

func saveAction(restore bool) {
	mu.Lock()
	if busy || choosing || launchActive || dest == "" || backupRoot == "" {
		mu.Unlock()
		return
	}
	busy = true
	operation = "Backing up saves"
	if restore {
		operation = "Restoring saves"
	}
	target, backup := dest, backupRoot
	mu.Unlock()
	finish := func() { mu.Lock(); busy = false; mu.Unlock() }
	root, e := saveRoot(target, backup)
	if e != nil {
		saveResult(fmt.Sprintf("Save operation: %v", e), true)
		finish()
		return
	}
	src := ""
	if restore {
		src = chooseSnapshot(root)
		if src == "" {
			finish()
			return
		}
		if themedMessage(hwnd, ptr("Restore saves from:\n"+src+"\n\nExisting saves for matching profiles will be replaced. Close Larp first. Continue?"), ptr("Confirm save restore"), 0x124) != 6 {
			finish()
			return
		}
	}
	go func() {
		defer finish()
		if restore {
			if e := running(); e != nil {
				saveResult(fmt.Sprintf("Save operation stopped: %v. Close Larp and retry.", e), true)
				return
			}
		}
		if restore {
			if e := restoreSaves(target, root, src); e != nil {
				saveResult(fmt.Sprintf("Restore failed: %v", e), true)
			} else {
				saveResult("Save restore complete: "+src, false)
			}
		} else {
			p, e := snapshot(target, root)
			if e != nil {
				saveResult(fmt.Sprintf("Save backup failed: %v", e), true)
			} else {
				saveResult("Save backup complete: "+p, false)
			}
		}
	}()
}
