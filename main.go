package main

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"

	"runtime"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

var buildChannel = "stable"
var channelButton uintptr

func channelLabel() string {
	return "Build channel: " + strings.ToUpper(buildChannel) + " (click to change)"
}

var dest string
var destLabel, backupLabel uintptr
var backupRoot string
var choosing bool
var notifyEnabled = true
var pendingNotice string
var nexusResult, nexusPath string
var trayAdded bool
var taskbarCreated uintptr
var notifyButton uintptr
var approvalButton uintptr
var requireApproval = true
var pendingApproval *approvalRequest
var pendingBuild *buildRequest

type buildRequest struct {
	choices []string
	answer  chan int
}

func chooseBuild(choices []string) int {
	r := &buildRequest{choices, make(chan int, 1)}
	mu.Lock()
	pendingBuild = r
	mu.Unlock()
	return <-r.answer
}

type approvalRequest struct {
	tag, target, key string
	answer           chan int
}

func approve(target, key, tag string, unverified bool) (bool, error) {
	skip := versionFile(target) + ".skipped"
	if b, _ := os.ReadFile(skip); string(b) == key {
		logf("Skipped %s; waiting for another release", tag)
		return false, nil
	}
	mu.Lock()
	if !requireApproval && !unverified {
		mu.Unlock()
		return true, nil
	}
	req := &approvalRequest{tag, target, key, make(chan int, 1)}
	pendingApproval = req
	mu.Unlock()
	logf("Update %s available; awaiting approval", tag)
	decision := <-req.answer
	if decision == 2 {
		if e := os.WriteFile(skip, []byte(key), 0600); e != nil {
			return false, e
		}
		logf("Skipped %s; waiting for another release", tag)
	}
	if decision == 0 {
		logf("Deferred %s until next check", tag)
	}
	return decision == 1, nil
}
func approvalLabel() string {
	if requireApproval {
		return "Ask before updating: ON"
	}
	return "Ask before updating: OFF"
}

type notifyData struct {
	Size                uint32
	Window              uintptr
	ID, Flags, Callback uint32
	Icon                uintptr
	Tip                 [128]uint16
	State, StateMask    uint32
	Info                [256]uint16
	Timeout             uint32
	Title               [64]uint16
	InfoFlags           uint32
	Guid                [16]byte
	BalloonIcon         uintptr
}

func appIcon() uintptr {
	inst, _, _ := kernel.NewProc("GetModuleHandleW").Call(0)
	h := call("LoadIconW", inst, 1)
	if h == 0 {
		h = call("LoadIconW", 0, 32512)
	}
	return h
}

func tray(action uintptr, message string) bool {
	return trayMessage(action, message, "Larpcity update available", 1)
}

func trayMessage(action uintptr, message, title string, flags uint32) bool {
	d := notifyData{Window: hwnd, ID: 1}
	d.Size = uint32(unsafe.Sizeof(d))
	if action == 0 {
		d.Flags = 7
		d.Callback = 0x8001
		d.Icon = appIcon()
		copy(d.Tip[:], syscall.StringToUTF16("Larpcity Launcher & Updater"))
	}
	if message != "" {
		d.Flags = 0x10
		d.InfoFlags = flags
		copy(d.Info[:], syscall.StringToUTF16(message))
		copy(d.Title[:], syscall.StringToUTF16(title))
	}
	r, _, _ := shell.NewProc("Shell_NotifyIconW").Call(action, uintptr(unsafe.Pointer(&d)))
	return r != 0
}
func notice(dest, key, tag string) {
	mu.Lock()
	defer mu.Unlock()
	if !notifyEnabled {
		return
	}
	file := versionFile(dest) + ".notified"
	old, _ := os.ReadFile(file)
	if string(old) == key {
		return
	}
	pendingNotice = "Release " + tag + " is available. Open the updater to approve or skip this release."
	noticeFile, noticeKey = file, key
}

var noticeFile, noticeKey string

var closeMode = "ask"
var closeButton uintptr

func closeLabel() string {
	switch closeMode {
	case "tray":
		return "Close behaviour: Minimise to tray"
	case "exit":
		return "Close behaviour: Exit fully"
	default:
		return "Close behaviour: Ask every time"
	}
}

func notificationLabel() string {
	if notifyEnabled {
		return "Tray notifications: ON"
	}
	return "Tray notifications: OFF"
}

var client = &http.Client{Timeout: 45 * time.Minute}
var catalogClient = &http.Client{Timeout: 15 * time.Second}
var releaseNotesURL = githubProvider.Notes
var home string
var mu sync.Mutex
var status = "Ready"
var busy bool
var launchActive bool  // guarded by mu; independent of managed work
var shuttingDown bool  // protected by mu
var operation string   // protected by mu
var exitAfterWork bool // UI thread only
func phase(s string)   { mu.Lock(); operation = s; mu.Unlock() }

var hwnd uintptr
var user = syscall.NewLazyDLL("user32.dll")
var kernel = syscall.NewLazyDLL("kernel32.dll")

func call(n string, a ...uintptr) uintptr { r, _, _ := user.NewProc(n).Call(a...); return r }
func ptr(s string) uintptr                { return uintptr(unsafe.Pointer(syscall.StringToUTF16Ptr(s))) }
func logf(f string, a ...interface{}) {
	s := fmt.Sprintf(f, a...)
	mu.Lock()
	status = s
	mu.Unlock()
	if f, e := os.OpenFile(filepath.Join(home, "update.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600); e == nil {
		fmt.Fprintln(f, time.Now().Format(time.RFC3339), s)
		f.Close()
	}
}

func get(url string) (*http.Response, error) {
	r, e := http.NewRequest("GET", url, nil)
	if e != nil {
		return nil, e
	}
	r.Header.Set("User-Agent", "LarpcityLauncherUpdater/2.6.20")
	c := client
	if url == githubProvider.API || url == forgejoProvider.API {
		c = catalogClient
	}
	v, e := c.Do(r)
	if e != nil {
		return nil, e
	}
	if v.StatusCode != 200 {
		v.Body.Close()
		return nil, fmt.Errorf("HTTP %d", v.StatusCode)
	}
	return v, nil
}
func running() error {
	h, e := syscall.CreateToolhelp32Snapshot(2, 0)
	if e != nil {
		return e
	}
	defer syscall.CloseHandle(h)
	var p syscall.ProcessEntry32
	p.Size = uint32(unsafe.Sizeof(p))
	for e = syscall.Process32First(h, &p); e == nil; e = syscall.Process32Next(h, &p) {
		if strings.EqualFold(syscall.UTF16ToString(p.ExeFile[:]), "larp.exe") {
			return fmt.Errorf("Larp is running; update deferred")
		}
	}
	if e == syscall.ERROR_NO_MORE_FILES {
		return nil
	}
	return e
}
func protected(p string) bool {
	p = strings.ToLower(filepath.ToSlash(p))
	for _, v := range strings.Split(p, "/") {
		switch v {
		case "cache", "data", "logs", "save", "saves", "savedgames", "settings", "series-s.exe", "larpupdater.exe", "game-dir.txt":
			return true
		}
	}
	return strings.HasSuffix(p, ".ini") || strings.HasSuffix(p, ".sav") || strings.HasSuffix(p, ".cfg")
}
func safe(root, p string) error {
	for q := filepath.Join(root, p); ; q = filepath.Dir(q) {
		i, e := os.Lstat(q)
		if e == nil {
			if i.Mode()&os.ModeSymlink != 0 {
				return fmt.Errorf("link refused: %s", q)
			}
			if d, ok := i.Sys().(*syscall.Win32FileAttributeData); ok && d.FileAttributes&0x400 != 0 {
				return fmt.Errorf("reparse point refused: %s", q)
			}
		} else if !os.IsNotExist(e) {
			return e
		}
		if q == root || filepath.Dir(q) == q {
			break
		}
	}
	return nil
}
func copyfile(a, b string) error {
	if e := os.MkdirAll(filepath.Dir(b), 0755); e != nil {
		return e
	}
	r, e := os.Open(a)
	if e != nil {
		return e
	}
	defer r.Close()
	w, e := os.Create(b)
	if e != nil {
		return e
	}
	_, e = io.Copy(w, r)
	ce := w.Close()
	if e != nil {
		return e
	}
	return ce
}
func versionFile(dest string) string {
	if strings.EqualFold(filepath.Clean(dest), `H:\Larp`) {
		return filepath.Join(home, "installed.txt")
	}
	sum := sha256.Sum256([]byte(strings.ToLower(filepath.Clean(dest))))
	return filepath.Join(home, fmt.Sprintf("installed-%x.txt", sum))
}
func update(dest, backupRoot, channel string, manual bool, mode string) error {
	if _, e := os.Stat(filepath.Join(dest, "bin", "larp.exe")); e != nil {
		return fmt.Errorf("Existing Larp installation not found")
	}
	logf("Checking LARPCITY releases (%s channel)...", channel)
	rs, provider, e := releaseCatalog(get)
	if e != nil {
		return e
	}
	logf("Release provider: %s", provider.Name)
	mu.Lock()
	releaseNotesURL = provider.Notes
	mu.Unlock()
	var a Asset
	var rel Release
	if manual {
		sort.SliceStable(rs, func(i, j int) bool { return rs[i].Published.After(rs[j].Published) })
		var choices []string
		var assets []Asset
		var releases []Release
		for _, v := range rs {
			if v.Draft || classify(v.Tag, v.Prerelease) == "unknown" {
				continue
			}
			for _, x := range v.Assets {
				if !strings.HasSuffix(strings.ToLower(x.Name), "windows-full.zip") || !provider.allows(x) {
					continue
				}
				choices = append(choices, provider.buildLabel(v, x))
				assets = append(assets, x)
				releases = append(releases, v)
				break
			}
		}
		if len(choices) == 0 {
			return fmt.Errorf("No full Windows builds available")
		}
		phase("Waiting for build selection")
		d := chooseBuild(choices)
		if d < 0 || d >= len(assets) {
			return nil
		}
		a, rel = assets[d], releases[d]
	} else {
		for _, v := range rs {
			if v.Draft || !accepts(channel, v.Tag, v.Prerelease) || v.Published.Before(rel.Published) {
				continue
			}
			for _, x := range v.Assets {
				if provider.allows(x) && strings.HasSuffix(strings.ToLower(x.Name), "windows-update.zip") && !strings.Contains(strings.ToLower(v.Tag), "amd") && !strings.Contains(strings.ToLower(v.Tag), "linux") {
					a = x
					rel = v
					break
				}
			}
		}
	}
	if a.ID == 0 {
		return fmt.Errorf("No matching Windows update ZIP for %s channel on LARPCITY", channel)
	}
	key := releasePrefix + rel.Tag
	old, _ := os.ReadFile(versionFile(dest))
	previous := releaseKey(string(old), provider, rs)
	if !manual && previous == key {
		if previous != string(old) {
			if err := os.WriteFile(versionFile(dest), []byte(key), 0600); err != nil {
				return err
			}
		}
		logf("Up to date: %s — %s", rel.Tag, provider.Name)
		return nil
	}
	if b, _ := os.ReadFile(versionFile(dest) + ".skipped"); !manual && releaseKey(string(b), provider, rs) == key {
		logf("Skipped %s; waiting for another release", rel.Tag)
		return nil
	}
	if !manual {
		notice(dest, key, rel.Tag+" — "+provider.Name)
		if e := running(); e != nil {
			return e
		}
		phase("Waiting for update approval")
		label := rel.Tag + " — " + provider.Name
		if provider == forgejoProvider {
			label += " mirror (GitHub unavailable)"
		}
		unverified := !strings.HasPrefix(previous, releasePrefix)
		if unverified {
			label += ". The installed version is unknown. Check your version before installing"
		}
		allowed, err := approve(dest, key, label, unverified)
		if err != nil {
			return err
		}
		if !allowed {
			return nil
		}
	} else {
		if e := running(); e != nil {
			return e
		}
		root, e := saveRoot(dest, backupRoot)
		if e != nil {
			return e
		}
		phase("Backing up saves")
		if _, e = snapshot(dest, root); e != nil {
			return fmt.Errorf("Pre-downgrade save backup failed: %w", e)
		}
	}
	if e := running(); e != nil {
		return e
	}
	digest, e := provider.checksum(rel, a, get)
	if e != nil {
		return e
	}
	if !provider.allows(a) {
		return fmt.Errorf("Unexpected asset URL")
	}
	tmp, e := os.MkdirTemp(dest, ".larp-update-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(tmp)
	z := filepath.Join(tmp, "update.zip")
	logf("Downloading %s from %s: %s", rel.Tag, provider.Name, a.URL)
	phase("Downloading update")
	r, e := get(a.URL)
	if e != nil && provider == githubProvider {
		logf("GitHub download failed (%v). Checking Forgejo for %s", e, a.Name)
		a, e = mirrorAsset(rel.Tag, a.Name, get)
		if e != nil {
			return e
		}
		provider = forgejoProvider
		logf("Downloading %s from %s: %s", rel.Tag, provider.Name, a.URL)
		r, e = get(a.URL)
	}
	if e != nil {
		return e
	}
	defer r.Body.Close()
	w, e := os.Create(z)
	if e != nil {
		return e
	}
	h := sha256.New()
	buf := make([]byte, 256*1024)
	var n int64
	for {
		k, er := r.Body.Read(buf)
		if k > 0 {
			_, e = io.MultiWriter(w, h).Write(buf[:k])
			if e != nil {
				w.Close()
				return e
			}
			n += int64(k)
			if a.Size > 0 {
				mu.Lock()
				status = fmt.Sprintf("Downloading %s from %s: %d%%", rel.Tag, provider.Name, n*100/a.Size)
				mu.Unlock()
			}
		}
		if er == io.EOF {
			break
		}
		if er != nil {
			w.Close()
			return er
		}
	}
	w.Close()
	phase("Verifying checksum")
	if hex.EncodeToString(h.Sum(nil)) != digest {
		return fmt.Errorf("SHA-256 mismatch")
	}
	logf("Checksum verified: %s", rel.Tag)
	phase("Extracting update")
	zr, e := zip.OpenReader(z)
	if e != nil {
		return e
	}
	defer zr.Close()
	stage := filepath.Join(tmp, "stage")
	var paths []string
	seen := map[string]bool{}
	for _, f := range zr.File {
		p := strings.Split(strings.ReplaceAll(f.Name, `\`, "/"), "/")
		if len(p) < 2 || !strings.EqualFold(p[0], "larp") {
			continue
		}
		if f.FileInfo().IsDir() {
			continue
		}
		for _, s := range p[1:] {
			if s == "" || s == "." || s == ".." || strings.ContainsAny(s, `:< >|?*"`) || strings.HasSuffix(s, ".") {
				return fmt.Errorf("Unsafe archive path: %s", f.Name)
			}
		}
		if !f.Mode().IsRegular() {
			return fmt.Errorf("Nonregular archive entry")
		}
		name := filepath.Join(p[1:]...)
		if protected(name) {
			continue
		}
		if seen[strings.ToLower(name)] {
			return fmt.Errorf("Duplicate archive path")
		}
		seen[strings.ToLower(name)] = true
		if e = safe(dest, name); e != nil {
			return e
		}
		out := filepath.Join(stage, name)
		if e = os.MkdirAll(filepath.Dir(out), 0755); e != nil {
			return e
		}
		rr, e := f.Open()
		if e != nil {
			return e
		}
		ww, e := os.Create(out)
		if e != nil {
			rr.Close()
			return e
		}
		_, e = io.Copy(ww, rr)
		rr.Close()
		ce := ww.Close()
		if e != nil {
			return e
		}
		if ce != nil {
			return ce
		}
		paths = append(paths, name)
	}
	if !seen[`bin\larp.exe`] {
		return fmt.Errorf("Archive lacks Larp/bin/larp.exe")
	}
	if e = running(); e != nil {
		return e
	}
	if e = os.MkdirAll(backupRoot, 0755); e != nil {
		return fmt.Errorf("Backup location unavailable: %w", e)
	}
	if e = safe(backupRoot, ""); e != nil {
		return e
	}
	backup, e := os.MkdirTemp(backupRoot, time.Now().Format("20060102-150405")+"-")
	if e != nil {
		return e
	}
	if mode == "intelligent" {
		logf("Pre-install %s", indexCache(dest))
	}
	phase("Backing up installation files")
	if _, er := os.Stat(filepath.Join(dest, launchScript)); er == nil {
		if _, er = archiveLaunch(dest, backupRoot, "pre-build"); er != nil {
			return er
		}
	} else if !os.IsNotExist(er) {
		return er
	}
	existing := map[string]bool{}
	for _, p := range paths {
		if _, e = os.Stat(filepath.Join(dest, p)); e == nil {
			if e = copyfile(filepath.Join(dest, p), filepath.Join(backup, p)); e != nil {
				return e
			}
			existing[p] = true
		} else if !os.IsNotExist(e) {
			return e
		}
	}
	phase("Installing build (including rollback if needed)")
	var done []string
	for i, p := range paths {
		logf("Installing %d/%d: %s", i+1, len(paths), p)
		target := filepath.Join(dest, p)
		done = append(done, p)
		if e = copyfile(filepath.Join(stage, p), target); e != nil {
			for j := len(done) - 1; j >= 0; j-- {
				q := done[j]
				if existing[q] {
					if er := copyfile(filepath.Join(backup, q), filepath.Join(dest, q)); er != nil {
						logf("Rollback failed: %v", er)
					}
				} else {
					os.Remove(filepath.Join(dest, q))
				}
			}
			return e
		}
	}
	if e = os.WriteFile(versionFile(dest), []byte(key), 0600); e != nil {
		return e
	}
	if manual {
		if e = os.WriteFile(versionFile(dest)+".hold", []byte(rel.Tag), 0600); e != nil {
			return e
		}
	}
	logf("Installed %s — %s. Backup: %s", rel.Tag, provider.Name, backup)
	phase("Finishing update and cache management")
	afterCache(dest, mode, manual)
	return nil
}
func start() {
	mu.Lock()
	target := dest
	mu.Unlock()
	if _, e := os.Stat(versionFile(target) + ".hold"); e == nil {
		b, _ := os.ReadFile(versionFile(target) + ".hold")
		logf("Build pinned — %s. Click Check for updates to resume.", string(b))
		return
	}
	startMode(false)
}
func startMode(manual bool) {
	mu.Lock()
	if shuttingDown || busy || choosing || launchActive {
		mu.Unlock()
		return
	}
	if dest == "" || backupRoot == "" {
		status = "Select both destination and backup folders before updating."
		mu.Unlock()
		return
	}
	busy = true
	operation = "Checking releases"
	target := dest
	backupTarget := backupRoot
	channel := buildChannel
	mode := cacheMode
	mu.Unlock()
	go func() {
		if e := update(target, backupTarget, channel, manual, mode); e != nil {
			logf("Update stopped: %v", e)
		}
		mu.Lock()
		busy = false
		mu.Unlock()
	}()
}
func startup(enable bool) {
	exe, _ := os.Executable()
	args := []string{"add", `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, "/v", "LarpUpdater", "/t", "REG_SZ", "/d", `"` + exe + `"`, "/f"}
	if !enable {
		args = []string{"delete", `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, "/v", "LarpUpdater", "/f"}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, "reg", args...)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if e := c.Run(); e != nil {
		logf("Startup setting failed: %v", e)
	} else {
		logf("Windows startup enabled: %t", enable)
	}
}

var label uintptr
var shell = syscall.NewLazyDLL("shell32.dll")
var ole = syscall.NewLazyDLL("ole32.dll")

type browseInfo struct {
	Owner, Root, Display, Title uintptr
	Flags                       uint32
	Callback, Param             uintptr
	Image                       int32
}

func browse(isBackup bool) {
	mu.Lock()
	if busy || choosing || launchActive {
		mu.Unlock()
		return
	}
	choosing = true
	operation = "Selecting folder"
	mu.Unlock()
	defer func() { mu.Lock(); choosing = false; mu.Unlock() }()
	prompt := "Select your existing Larp installation folder"
	if isBackup {
		prompt = "Select backup storage folder"
	}
	target := pickFolder(prompt)
	if target == "" {
		return
	}
	if isBackup {
		if strings.EqualFold(target, backupRoot) {
			return
		}
		if dest != "" && within(dest, target) {
			toolError(fmt.Errorf("Choose a folder outside Larp"))
			return
		}
		exe, e := os.Executable()
		if e != nil {
			toolError(e)
			return
		}
		if themedMessage(hwnd, ptr("Restart using the selected backup folder? Existing data stays in the old folder."), ptr("Switch backup folder"), 0x34) != 6 {
			return
		}
		// Restart after releasing the single-instance mutex.
		restartFolder = target
		restartExe = exe
		finishExit(hwnd)
		return
	}

	if within(target, backupRoot) {
		themedMessage(hwnd, ptr("Choose a separate installation folder."), ptr("Invalid Larp folder"), 0x30)
		return
	}
	info, e := os.Stat(filepath.Join(target, "bin", "larp.exe"))
	if e != nil || !info.Mode().IsRegular() {
		themedMessage(hwnd, ptr("Select the folder containing bin\\larp.exe."), ptr("Invalid Larp folder"), 0x30)
		return
	}
	if e = os.WriteFile(filepath.Join(home, "destination.txt"), []byte(target), 0600); e != nil {
		themedMessage(hwnd, ptr(e.Error()), ptr("Cannot save destination"), 0x30)
		return
	}
	mu.Lock()
	dest = target
	mu.Unlock()
	call("SetWindowTextW", destLabel, ptr(target))
	logf("Destination changed: %s. Click Check now to update.", target)
}

var gdi = syscall.NewLazyDLL("gdi32.dll")
var buttonFont, launchFont uintptr
var darkBrush, buttonBrush, disabledBrush, pinkBrush, cyanBrush, uiFont, headingFont, sectionFont uintptr
var sectionLabels = map[uintptr]bool{}
var statusLabels = map[uintptr]bool{}

func gc(n string, a ...uintptr) uintptr { r, _, _ := gdi.NewProc(n).Call(a...); return r }

type rect struct{ Left, Top, Right, Bottom int32 }
type drawItem struct {
	Type, ID, Item, Action, State uint32
	Window, DC                    uintptr
	Rect                          rect
	Data                          uintptr
}

// Called on the GUI thread after active managed work has finished.
func finishExit(h uintptr) {
	mu.Lock()
	shuttingDown = true
	mu.Unlock()
	call("KillTimer", h, 1)
	call("KillTimer", h, 2)
	if trayAdded {
		tray(2, "")
		trayAdded = false
	}
	client.CloseIdleConnections()
	logf("Full exit: managed work finished; stopping launcher.")
	call("DestroyWindow", h)
	call("PostQuitMessage", 0)
}

func wnd(h, m, w, l uintptr) uintptr {
	mu.Lock()
	stopping := shuttingDown
	mu.Unlock()
	if stopping && (m == 0x111 || m == 0x113 || m == 0x8001 || m == 0x8002 || m == taskbarCreated && taskbarCreated != 0) {
		return 0
	}
	if taskbarCreated != 0 && m == taskbarCreated {
		trayAdded = tray(0, "")
		return 0
	}
	switch m {
	case 0x8002:
		mu.Lock()
		message, failed := saveMessage, saveFailed
		mu.Unlock()
		flags := uintptr(0x40)
		if failed {
			flags = 0x30
		}
		if call("IsWindowVisible", h) == 0 || call("IsIconic", h) != 0 {
			if notifyEnabled {
				if !trayAdded {
					trayAdded = tray(0, "")
				}
				if trayAdded {
					kind := uint32(1)
					if failed {
						kind = 2
					}
					trayMessage(1, message, "Save Game Manager", kind)
				}
			}
		} else {
			themedMessage(h, ptr(message), ptr("Save Game Manager"), flags)
		}
		return 0
	case 0x8001:
		if l == 0x202 || l == 0x205 || l == 0x405 || l == 0x203 {
			call("ShowWindow", h, 9)
			call("SetForegroundWindow", h)
		}
		return 0
	case 0x138, 0x135:
		gc("SetTextColor", w, themeText)
		gc("SetBkColor", w, themeBackground)
		if sectionLabels[l] {
			gc("SetTextColor", w, themeCyan)
		}
		if statusLabels[l] {
			gc("SetBkColor", w, themeControl)
			return buttonBrush
		}
		return darkBrush
	case 0x2B:
		if l == 0 {
			break
		}
		d := (*drawItem)(unsafe.Pointer(l))
		if d.ID == 32 && d.Type == 5 {
			drawBrandGradient(d.DC, d.Rect)
			return 1
		}
		if d.ID == 31 && d.Type == 5 {
			call("FillRect", d.DC, rp(&d.Rect), darkBrush)
			saved := gc("SaveDC", d.DC)
			gc("SelectObject", d.DC, subtitleFont)
			gc("SetBkMode", d.DC, 1)
			gc("SetTextColor", d.DC, themeSubtitle)
			gc("SetTextCharacterExtra", d.DC, 2)
			call("DrawTextW", d.DC, ptr("SYNTHWAVE EDITION | V2.6.20"), ^uintptr(0), rp(&d.Rect), 0x824)
			if saved != 0 {
				gc("RestoreDC", d.DC, saved)
			}
			return 1
		}
		if d.ID == 30 && d.Type == 5 {
			call("FillRect", d.DC, rp(&d.Rect), darkBrush)
			drawGradientTrack(d.DC, d.Rect, int(d.Rect.Right-d.Rect.Left))
			return 1
		}
		if d.Window == progressBar && progressBar != 0 {
			drawTaskGradient(d.DC, d.Rect, taskPercent)
			return 1
		}
		if d.Type != 4 {
			break
		}
		brush := buttonBrush
		color := uintptr(themeText)
		if d.ID == 1 || d.ID == 20 || d.ID == 21 {
			brush = pinkBrush
			color = themeInk
			if d.ID == 21 {
				brush = cyanBrush
			}
		}
		if d.State&4 != 0 {
			brush = disabledBrush
			color = themeMuted
		}
		roundedFill(d.DC, d.Rect, brush)
		if d.State&1 != 0 {
			call("FrameRect", d.DC, uintptr(unsafe.Pointer(&d.Rect)), darkBrush)
		}
		font := buttonFont
		if d.ID == 20 || d.ID == 21 {
			font = launchFont
		}
		gc("SelectObject", d.DC, font)
		gc("SetBkMode", d.DC, 1)
		gc("SetTextColor", d.DC, color)
		var buf [256]uint16
		n := call("GetWindowTextW", d.Window, uintptr(unsafe.Pointer(&buf[0])), 256)
		call("DrawTextW", d.DC, uintptr(unsafe.Pointer(&buf[0])), n, uintptr(unsafe.Pointer(&d.Rect)), 0x825)
		if d.State&0x10 != 0 {
			r := d.Rect
			r.Left += 3
			r.Top += 3
			r.Right -= 3
			r.Bottom -= 3
			themedFocus(d.DC, r, color)
		}
		return 1
	case 0x111:
		if exitAfterWork && w&65535 != 19 {
			return 0
		}
		switch w & 65535 {
		case 20:
			launchProfile("series-s.cmd")
		case 21:
			launchProfile("series-x.cmd")
		case 22:
			editConfig("data/settings.ini")
		case 23:
			editConfig("controls.ini")
		case 24:
			editConfig("options.ini")
		case 25:
			editConfig(launchScript)
		case 26:
			launchBackupAction(false)
		case 28:
			dlssManage()
		case 27:
			launchBackupAction(true)
		case 11:
			saveAction(false)
		case 12:
			saveAction(true)
		case 16:
			mu.Lock()
			if busy || choosing || launchActive {
				mu.Unlock()
				return 0
			}
			next := map[string]string{"intelligent": "ask", "ask": "auto", "auto": "manual", "manual": "off", "off": "intelligent"}[cacheMode]
			if e := os.WriteFile(filepath.Join(home, "shader-cleanup.txt"), []byte(next), 0600); e == nil {
				cacheMode = next
			}
			mu.Unlock()
			call("SetWindowTextW", cacheButton, ptr(cacheLabel()))
			call("InvalidateRect", cacheButton, 0, 1)
		case 19:
			progressMu.Lock()
			if activeCache != nil {
				activeCache.cancel.Store(true)
			}
			progressMu.Unlock()
		case 17:
			cacheAction(false)
		case 18:
			cacheAction(true)
		case 15:
			startMode(true)
		case 1:
			marker := versionFile(dest)
			if tag, err := os.ReadFile(marker + ".hold"); err == nil && len(tag) > 0 {
				if err := os.WriteFile(marker, []byte(releasePrefix+string(tag)), 0600); err != nil {
					logf("Cannot resume updates: %v", err)
					return 0
				}
			}
			os.Remove(marker + ".hold")
			start()
		case 2:
			themedMessage(hwnd, ptr("Automatic startup is disabled in portable mode. Use an explicit command line with --backup-folder if needed."), ptr("Portable mode"), 0x40)
		case 3:
			go startup(false)
		case 5:
			browse(false)
		case 6:
			browse(true)
		case 8:
			mu.Lock()
			next := !notifyEnabled
			value := "off"
			if next {
				value = "on"
			}
			if e := os.WriteFile(filepath.Join(home, "notifications.txt"), []byte(value), 0600); e != nil {
				mu.Unlock()
				logf("Cannot save notification preference: %v", e)
				return 0
			}
			notifyEnabled = next
			if !next {
				pendingNotice = ""
			}
			caption := notificationLabel()
			mu.Unlock()
			call("SetWindowTextW", notifyButton, ptr(caption))
			call("InvalidateRect", notifyButton, 0, 1)
		case 14:
			mu.Lock()
			if busy || choosing || launchActive {
				mu.Unlock()
				return 0
			}
			next := map[string]string{"stable": "rc", "rc": "test", "test": "stable"}[buildChannel]
			if e := os.WriteFile(filepath.Join(home, "build-channel.txt"), []byte(next), 0600); e != nil {
				mu.Unlock()
				logf("Cannot save build channel: %v", e)
				return 0
			}
			buildChannel = next
			caption := channelLabel()
			mu.Unlock()
			call("SetWindowTextW", channelButton, ptr(caption))
			call("InvalidateRect", channelButton, 0, 1)
			logf("Build channel changed to %s; check for updates to apply", next)
		case 13:
			next := "ask"
			switch closeMode {
			case "ask":
				next = "tray"
			case "tray":
				next = "exit"
			}
			if e := os.WriteFile(filepath.Join(home, "close-mode.txt"), []byte(next), 0600); e != nil {
				logf("Cannot save close preference: %v", e)
				return 0
			}
			closeMode = next
			call("SetWindowTextW", closeButton, ptr(closeLabel()))
			call("InvalidateRect", closeButton, 0, 1)
		case 10:
			mu.Lock()
			notes := releaseNotesURL
			mu.Unlock()
			go func() { exec.Command("explorer", notes).Start() }()
		case 9:
			mu.Lock()
			if busy || choosing || launchActive {
				mu.Unlock()
				return 0
			}
			next := !requireApproval
			value := "off"
			if next {
				value = "on"
			}
			if e := os.WriteFile(filepath.Join(home, "approval.txt"), []byte(value), 0600); e != nil {
				mu.Unlock()
				logf("Cannot save approval preference: %v", e)
				return 0
			}
			requireApproval = next
			caption := approvalLabel()
			mu.Unlock()
			call("SetWindowTextW", approvalButton, ptr(caption))
			call("InvalidateRect", approvalButton, 0, 1)
		case 7:
			mu.Lock()
			root := backupRoot
			mu.Unlock()
			if root == "" {
				logf("Select a backup folder first.")
				return 0
			}
			go func() {
				if e := os.MkdirAll(root, 0755); e != nil {
					logf("Backup folder unavailable: %v", e)
					return
				}
				exec.Command("explorer", root).Start()
			}()
		case 4:
			go func() { exec.Command("explorer", home).Start() }()
		}
		return 0
	case 0x113:
		if modalActive {
			return 0
		}
		mu.Lock()
		s := status
		cr := cacheRequest
		cacheRequest = nil
		br := pendingBuild
		req := pendingApproval
		hidden := call("IsWindowVisible", h) == 0 || call("IsIconic", h) != 0
		if hidden && !exitAfterWork {
			req = nil
			br = nil
		} else {
			pendingApproval = nil
			pendingBuild = nil
		}
		if notifyEnabled && pendingNotice != "" {
			if !trayAdded {
				trayAdded = tray(0, "")
			}
			if trayAdded && tray(1, pendingNotice) {
				os.WriteFile(noticeFile, []byte(noticeKey), 0600)
				pendingNotice = ""
			}
		}
		nr, np := nexusResult, nexusPath
		if !hidden {
			nexusResult, nexusPath = "", ""
		}
		b := busy || choosing || launchActive
		gameLaunching := launchActive
		op := operation
		configured := dest != "" && backupRoot != ""
		hasBackup := backupRoot != ""
		mu.Unlock()
		if !configured && !b {
			s = "Select both destination and backup folders before updating."
		}
		checkEnabled := uintptr(0)
		if configured && !b {
			checkEnabled = 1
		}
		call("EnableWindow", call("GetDlgItem", h, 1), checkEnabled)
		call("EnableWindow", call("GetDlgItem", h, 15), checkEnabled)
		call("EnableWindow", call("GetDlgItem", h, 11), checkEnabled)
		call("EnableWindow", call("GetDlgItem", h, 12), checkEnabled)
		backupEnabled := uintptr(0)
		if hasBackup && !b {
			backupEnabled = 1
		}
		call("EnableWindow", call("GetDlgItem", h, 7), backupEnabled)
		enabled := uintptr(1)
		if b {
			enabled = 0
		}
		call("EnableWindow", call("GetDlgItem", h, 5), enabled)
		call("EnableWindow", call("GetDlgItem", h, 6), enabled)
		call("EnableWindow", approvalButton, enabled)
		call("EnableWindow", channelButton, enabled)
		if exitAfterWork {
			s = "Exit scheduled after current operation.\n" + s
		}
		call("SetWindowTextW", label, ptr(s))
		ps, percent, active := cacheDisplay()
		if gameLaunching {
			ps = "Game session active — conflicting operations paused"
		} else if !active && b && op != "" {
			ps = "Current task: " + op + " (cancellation unavailable)"
		}
		call("SetWindowTextW", progressLabel, ptr(ps))
		if taskPercent != percent {
			taskPercent = percent
			call("InvalidateRect", progressBar, 0, 0)
		}
		caption, cancellable := taskButtonState(b, op)
		if gameLaunching {
			caption, cancellable = "Game running", false
		}
		call("SetWindowTextW", cancelButton, ptr(caption))
		ce := uintptr(0)
		if cancellable {
			ce = 1
		}
		call("EnableWindow", cancelButton, ce)
		for _, id := range []uintptr{16, 17, 18, 20, 21, 22, 23, 24, 25, 26, 27, 28} {
			call("EnableWindow", call("GetDlgItem", h, id), enabled)
		}
		if nr != "" && !hidden && !exitAfterWork {
			if np != "" {
				msg := "DLSS Nexus download completed successfully.\nThe package checksum was verified and files extracted."
				if strings.Contains(nr, "already up to date") {
					msg = nr
				}
				if themedMessage(h, ptr(msg+"\n\nWould you like to run DLSS Nexus now?\n\nDLSS Nexus is a third-party application. Its storage and network behaviour have not been audited; it may write outside your chosen backup folder."), ptr("DLSS Nexus download complete"), 0x34) == 6 {
					if err := runDownloadedNexus(np); err != nil {
						toolError(err)
					}
				}
			} else {
				themedMessage(h, ptr(nr), ptr("DLSS Nexus"), 0x30)
			}
		}
		if cr != nil && (hidden || exitAfterWork) {
			cr <- false
			logf("Shader cache cleanup deferred: updater is in background; use manual cleanup if needed.")
		} else if cr != nil {
			cr <- (themedMessage(h, ptr("Installation succeeded. Clean Larp shader and pipeline caches now? First launch may stutter while rebuilding."), ptr("Shader cache cleanup"), 0x34) == 6)
		}
		if br != nil {
			if exitAfterWork {
				br.answer <- -1
			} else {
				br.answer <- buildDropdown(h, br.choices)
			}
		}
		if req != nil && exitAfterWork {
			req.answer <- 0
		} else if req != nil {
			result := themedMessage(h, ptr("Available update: "+req.tag+".\n\nYes: Install update\nNo: Skip this release\nCancel: Remind me in 30 minutes"), ptr("Larpcity update approval"), 0x00040223)
			decision := 0
			if result == 6 {
				decision = 1
			}
			if result == 7 {
				decision = 2
			}
			req.answer <- decision
		}
		if exitAfterWork && !b {
			finishExit(h)
			return 0
		}
		if w == 2 && !exitAfterWork {
			start()
		}
		return 0
	case 0x10:
		if modalActive {
			return 0
		}
		logf("Main window received WM_CLOSE")
		mu.Lock()
		b := busy || choosing
		op := operation
		mu.Unlock()
		if b {
			progressMu.Lock()
			task := activeCache
			progressMu.Unlock()
			title, body := exitPrompt(op, task != nil, task != nil && task.clean, exitAfterWork)
			result := themedMessage(h, ptr(body), ptr(title), 0x33)
			if result == 6 {
				exitAfterWork = true
			}
			if result == 7 {
				if task != nil && op == "Standalone cache task" {
					progressMu.Lock()
					if activeCache == task {
						task.cancel.Store(true)
					}
					progressMu.Unlock()
					exitAfterWork = true
				} else {
					exitAfterWork = false
				}
			}
			return 0
		}
		result := uintptr(0)
		switch closeMode {
		case "tray":
			result = 6
		case "exit":
			result = 7
		default:
			result = themedMessage(h, ptr("What would you like to do?\n\nYes: Minimise to tray (continue checking for updates)\nNo: Exit fully (stop background checks)\nCancel: Keep the window open"), ptr("Close Larpcity Launcher & Updater"), 0x00000323)
		}
		if result == 6 {
			if !trayAdded {
				trayAdded = tray(0, "")
			}
			if !trayAdded {
				themedMessage(h, ptr("The tray icon could not be created. The updater will remain open."), ptr("Larp Updater"), 0x30)
				return 0
			}
			call("ShowWindow", h, 0)
		} else if result == 7 {
			mu.Lock()
			b = busy || choosing
			if !b {
				shuttingDown = true
			}
			mu.Unlock()
			if b {
				themedMessage(h, ptr("An operation started while the exit dialog was open. Close again to review its status."), ptr("Larp Updater"), 0)
				return 0
			}
			finishExit(h)
		}
		return 0
	case 2:
		logf("Main window destroyed (WM_DESTROY)")
		if trayAdded {
			tray(2, "")
		}
		call("PostQuitMessage", 0)
		return 0
	}
	return call("DefWindowProcW", h, m, w, l)
}

type wc struct {
	Style                                          uint32
	Proc                                           uintptr
	Cls, Wnd                                       int32
	Instance, Icon, Cursor, Background, Menu, Name uintptr
}

func main() {
	runMain()
	os.Exit(0)
}

func runMain() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := ole.NewProc("CoInitializeEx").Call(0, 2)
	_ = hr // Process-scoped COM apartment; OS releases it on explicit process exit.
	mutex, _, err := kernel.NewProc("CreateMutexW").Call(0, 0, ptr("Local\\LarpUpdater"))
	if mutex == 0 || err == syscall.Errno(183) {
		if mutex != 0 {
			kernel.NewProc("CloseHandle").Call(mutex)
		}
		return
	}
	defer func() {
		kernel.NewProc("CloseHandle").Call(mutex)
		if restartFolder != "" {
			exec.Command(restartExe, "--backup-folder", restartFolder).Start()
		}
	}()
	explicit := len(os.Args) == 3 && os.Args[1] == "--backup-folder"
	if explicit {
		backupRoot = filepath.Clean(os.Args[2])
	} else {
		remembered, e := readStoragePointer()
		if e == nil {
			backupRoot = remembered
		} else if !os.IsNotExist(e) {
			call("MessageBoxW", 0, ptr(e.Error()), ptr("Storage pointer unavailable"), 0x30)
		}
	}
	for {
		if backupRoot == "" {
			backupRoot = pickFolder("Select backup folder for all Larpcity Launcher & Updater data")
		}
		if backupRoot == "" {
			return
		}
		if e := initStorage(backupRoot); e != nil {
			call("MessageBoxW", 0, ptr(e.Error()), ptr("Backup storage unavailable"), 0x10)
			backupRoot = ""
			continue
		}
		break
	}
	if b, e := os.ReadFile(filepath.Join(home, "shader-cleanup.txt")); e == nil {
		switch string(b) {
		case "intelligent", "ask", "auto", "manual", "off":
			cacheMode = string(b)
		}
	}
	if b, e := os.ReadFile(filepath.Join(home, "build-channel.txt")); e == nil {
		switch string(b) {
		case "stable", "rc", "test":
			buildChannel = string(b)
		}
	}
	if b, e := os.ReadFile(filepath.Join(home, "approval.txt")); e == nil {
		requireApproval = string(b) != "off"
	}
	if b, e := os.ReadFile(filepath.Join(home, "close-mode.txt")); e == nil {
		switch string(b) {
		case "ask", "tray", "exit":
			closeMode = string(b)
		}
	}
	if b, e := os.ReadFile(filepath.Join(home, "notifications.txt")); e == nil {
		notifyEnabled = string(b) != "off"
	}
	if b, e := os.ReadFile(filepath.Join(home, "destination.txt")); e == nil && filepath.IsAbs(string(b)) {
		dest = filepath.Clean(string(b))
	}
	if dest != "" && within(dest, backupRoot) {
		call("MessageBoxW", 0, ptr("Backup folder must be outside the installation."), ptr("Invalid storage"), 0x10)
		return
	}
	if e := writeStoragePointer(backupRoot); e != nil {
		call("MessageBoxW", 0, ptr("Backup storage is usable, but LarpcityLauncherUpdater.ini could not be saved. You may need to select the folder again next launch.\n"+e.Error()), ptr("Storage pointer not saved"), 0x30)
	}
	inst, _, _ := kernel.NewProc("GetModuleHandleW").Call(0)
	name := ptr("LarpUpdaterWindow")
	darkBrush = gc("CreateSolidBrush", themeBackground)
	buttonBrush = gc("CreateSolidBrush", themeControl)
	disabledBrush = gc("CreateSolidBrush", themeDisabled)
	pinkBrush = gc("CreateSolidBrush", themePink)
	cyanBrush = gc("CreateSolidBrush", themeCyan)
	defer loadTypography()()
	c := wc{Proc: syscall.NewCallback(wnd), Instance: inst, Icon: appIcon(), Background: darkBrush, Name: name, Cursor: call("LoadCursorW", 0, 32512)}
	call("RegisterClassW", uintptr(unsafe.Pointer(&c)))
	x, y := startupPosition(730, 1100)
	hwnd = call("CreateWindowExW", 0, name, ptr("Larpcity Launcher & Updater v2.6.20"), 0x10CA0000, x, y, 730, 1100, 0, 0, inst, 0)
	dwm := syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
	if dwm.Find() == nil {
		on := uint32(1)
		r, _, _ := dwm.Call(hwnd, 20, uintptr(unsafe.Pointer(&on)), 4)
		if r != 0 {
			dwm.Call(hwnd, 19, uintptr(unsafe.Pointer(&on)), 4)
		}
	}
	darkWindow(hwnd)
	child := func(class, text string, x, y, w, h, id uintptr) uintptr {
		style := uintptr(0x50000000)
		if class == "STATIC" {
			style |= 0x80
		} // SS_NOPREFIX
		if class == "BUTTON" {
			style |= 0x1000B
		}
		c := call("CreateWindowExW", 0, ptr(class), ptr(text), style, x, y, w, h, hwnd, id, inst, 0)
		call("SendMessageW", c, 0x30, uiFont, 1)
		return c
	}
	section := func(text string, y uintptr) {
		c := child("STATIC", text, 24, y, 658, 19, 0)
		sectionLabels[c] = true
		call("SendMessageW", c, 0x30, sectionFont, 1)
	}
	call("CreateWindowExW", 0, ptr("STATIC"), ptr("LARPCITY LAUNCHER & UPDATER"), 0x5000000D, 24, 12, 658, 52, hwnd, 32, inst, 0)
	call("CreateWindowExW", 0, ptr("STATIC"), ptr("SYNTHWAVE EDITION | V2.6.20"), 0x5000000D, 24, 66, 658, 32, hwnd, 31, inst, 0)
	call("CreateWindowExW", 0, ptr("STATIC"), ptr(""), 0x5000000D, 24, 112, 658, 4, hwnd, 30, inst, 0)
	section("LARPCITY UPDATE MANAGEMENT", 140)
	label = child("STATIC", "Ready", 24, 162, 658, 46, 0)
	statusLabels[label] = true
	child("BUTTON", "Check for updates", 24, 214, 326, 36, 1)
	child("BUTTON", "Select build / downgrade", 360, 214, 322, 36, 15)
	channelButton = child("BUTTON", channelLabel(), 24, 256, 658, 30, 14)
	section("GAME LAUNCHER", 298)
	child("BUTTON", "Launch Series S", 24, 320, 326, 48, 20)
	child("BUTTON", "Launch Series X", 360, 320, 322, 48, 21)
	section("GAME CONFIGURATION", 380)
	child("BUTTON", "Settings", 24, 402, 212, 36, 22)
	child("BUTTON", "Controls", 246, 402, 212, 36, 23)
	child("BUTTON", "Options", 468, 402, 214, 36, 24)
	child("BUTTON", "Edit launch.ps1", 24, 442, 212, 32, 25)
	child("BUTTON", "Back up script", 246, 442, 212, 32, 26)
	child("BUTTON", "Restore script...", 468, 442, 214, 32, 27)
	section("SHADER CACHE MANAGEMENT", 484)
	cacheButton = child("BUTTON", cacheLabel(), 24, 506, 658, 32, 16)
	child("BUTTON", "Index shader caches", 24, 544, 326, 34, 17)
	child("BUTTON", "Clean shader caches now", 360, 544, 322, 34, 18)
	section("TASK MANAGEMENT", 584)
	progressLabel = child("STATIC", "Task progress: idle", 24, 606, 658, 76, 0)
	progressBar = call("CreateWindowExW", 0, ptr("STATIC"), ptr(""), 0x5000000D, 24, 690, 480, 18, hwnd, 29, inst, 0)
	cancelButton = child("BUTTON", "No active task", 514, 682, 168, 34, 19)
	section("SAVE GAME MANAGEMENT", 723)
	child("BUTTON", "Back up saves", 24, 745, 212, 34, 11)
	child("BUTTON", "Restore saves...", 246, 745, 212, 34, 12)
	child("BUTTON", "Open backup folder", 468, 745, 214, 34, 7)
	section("INSTALLATION & BACKUP LOCATIONS", 791)
	child("STATIC", "Installation", 24, 815, 110, 24, 0)
	destLabel = child("STATIC", dest, 140, 815, 420, 30, 0)
	child("BUTTON", "Browse...", 570, 811, 112, 30, 5)
	child("STATIC", "Backup folder", 24, 851, 110, 24, 0)
	backupLabel = child("STATIC", backupRoot, 140, 851, 420, 30, 0)
	child("BUTTON", "Browse...", 570, 847, 112, 30, 6)
	section("PREFERENCES & TOOLS", 887)
	approvalButton = child("BUTTON", approvalLabel(), 24, 909, 326, 30, 9)
	notifyButton = child("BUTTON", notificationLabel(), 360, 909, 322, 30, 8)
	closeButton = child("BUTTON", closeLabel(), 24, 945, 658, 30, 13)
	child("BUTTON", "Portable startup info", 24, 981, 212, 30, 2)
	child("BUTTON", "Remove old startup", 246, 981, 212, 30, 3)
	child("BUTTON", "Open logs", 468, 981, 214, 30, 4)
	child("BUTTON", "Manage DLSS 5", 24, 1017, 326, 30, 28)
	child("BUTTON", "Larpcity Release Notes", 360, 1017, 322, 30, 10)
	call("EnableWindow", cancelButton, 0)
	taskbarCreated = call("RegisterWindowMessageW", ptr("TaskbarCreated"))
	trayAdded = tray(0, "")
	if dest == "" || backupRoot == "" {
		call("EnableWindow", call("GetDlgItem", hwnd, 1), 0)
		call("SetWindowTextW", label, ptr("Select both destination and backup folders before updating."))
	}
	if backupRoot == "" {
		call("EnableWindow", call("GetDlgItem", hwnd, 7), 0)
	}
	logf("Launcher started: PID %d, v2.6.20", os.Getpid())
	call("SetTimer", hwnd, 1, 500, 0)
	call("SetTimer", hwnd, 2, 1800000, 0)
	start()
	var msg [64]byte
	for {
		r := call("GetMessageW", uintptr(unsafe.Pointer(&msg[0])), 0, 0, 0)
		if int32(r) <= 0 {
			logf("Main message loop ended: GetMessage result %d; launcher PID %d", int32(r), os.Getpid())
			break
		}
		call("TranslateMessage", uintptr(unsafe.Pointer(&msg[0])))
		call("DispatchMessageW", uintptr(unsafe.Pointer(&msg[0])))
	}
}
