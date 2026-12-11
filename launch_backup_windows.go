package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const launchScript = `bin\launch.ps1`

func launchArchiveDir(root, backup string) (string, error) {
	if backup == "" || !filepath.IsAbs(backup) {
		return "", fmt.Errorf("Select a backup folder first")
	}
	if within(root, backup) {
		return "", fmt.Errorf("Choose a backup folder outside the Larp installation")
	}
	sum := sha256.Sum256([]byte(strings.ToLower(filepath.Clean(root))))
	rel := filepath.Join("LaunchScriptBackups", fmt.Sprintf("%x", sum[:12]))
	if e := safe(backup, rel); e != nil {
		return "", e
	}
	return filepath.Join(backup, rel), nil
}
func archiveLaunch(root, backup, reason string) (string, error) {
	if e := safe(root, launchScript); e != nil {
		return "", e
	}
	b, e := os.ReadFile(filepath.Join(root, launchScript))
	if e != nil {
		return "", e
	}
	dir, e := launchArchiveDir(root, backup)
	if e != nil {
		return "", e
	}
	if e = os.MkdirAll(dir, 0700); e != nil {
		return "", e
	}
	f, e := os.CreateTemp(dir, time.Now().Format("20060102-150405")+"-"+reason+"-*.ps1")
	if e != nil {
		return "", e
	}
	name := f.Name()
	_, e = f.Write(b)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		os.Remove(name)
		return "", e
	}
	logf("Launch script backup: %s", name)
	return name, nil
}
func launchBackupAction(restore bool) {
	root, e := beginTool("Launch script backup management")
	if e != nil {
		toolError(e)
		return
	}
	defer endTool()
	if !restore {
		p, e := archiveLaunch(root, backupRoot, "manual")
		if e != nil {
			toolError(e)
			return
		}
		themedMessage(hwnd, ptr("Saved backup:\n"+p), ptr("Launch script backup"), 0x40)
		return
	}
	dir, e := launchArchiveDir(root, backupRoot)
	if e != nil {
		toolError(e)
		return
	}
	entries, e := os.ReadDir(dir)
	if e != nil {
		toolError(e)
		return
	}
	var names []string
	for _, v := range entries {
		if v.Type().IsRegular() && strings.HasSuffix(v.Name(), ".ps1") {
			names = append(names, v.Name())
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(names)))
	if len(names) == 0 {
		toolError(fmt.Errorf("No script backups found"))
		return
	}
	r := themedDialog(hwnd, ptr("Choose a backup. Older scripts may be incompatible with the current build. Review before restoring."), ptr("Restore launch.ps1"), 0x34, names)
	if r < 1000 || int(r-1000) >= len(names) {
		return
	}
	name := names[r-1000]
	if e = safe(dir, name); e != nil {
		toolError(e)
		return
	}
	b, e := os.ReadFile(filepath.Join(dir, name))
	if e != nil {
		toolError(e)
		return
	}
	out, ok := editText("Review backup before restoring", string(b))
	if !ok {
		return
	}
	if e = running(); e != nil {
		toolError(e)
		return
	}
	if e = safe(root, launchScript); e != nil {
		toolError(e)
		return
	}
	if _, e = archiveLaunch(root, backupRoot, "pre-restore"); e != nil {
		toolError(e)
		return
	}
	path := filepath.Join(root, launchScript)
	f, e := os.CreateTemp(filepath.Dir(path), ".launch-*")
	if e != nil {
		toolError(e)
		return
	}
	defer os.Remove(f.Name())
	_, e = f.WriteString(out)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e == nil {
		e = os.Rename(f.Name(), path)
	}
	if e != nil {
		toolError(e)
		return
	}
	logf("Restored launch script from %s", name)
}
