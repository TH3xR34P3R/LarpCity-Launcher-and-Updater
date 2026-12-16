package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"
	"unsafe"
)

func toolError(e error) {
	logf("Launcher: %v", e)
	themedMessage(hwnd, ptr(e.Error()), ptr("Launcher & settings"), 0x30)
}
func beginTool(name string) (string, error) {
	mu.Lock()
	defer mu.Unlock()
	if busy || choosing || launchActive || dest == "" {
		return "", fmt.Errorf("Select an installation and wait for current operations to finish")
	}
	if e := running(); e != nil {
		return "", e
	}
	busy = true
	operation = name
	return dest, nil
}
func endTool() { mu.Lock(); busy = false; mu.Unlock() }
func launchProfile(script string) {
	mu.Lock()
	if shuttingDown || busy || choosing || launchActive || dest == "" {
		mu.Unlock()
		toolError(fmt.Errorf("Select an installation and wait for current operations to finish"))
		return
	}
	root := dest
	if e := running(); e != nil {
		mu.Unlock()
		toolError(e)
		return
	}
	launchActive = true
	mu.Unlock()
	release := func() { mu.Lock(); launchActive = false; mu.Unlock() }
	if e := safe(root, script); e != nil {
		release()
		toolError(e)
		return
	}
	i, e := os.Stat(filepath.Join(root, script))
	if e != nil || !i.Mode().IsRegular() {
		release()
		toolError(fmt.Errorf("Cannot open launcher %s: %v", script, e))
		return
	}
	// Give the script its own process group and no inherited console. Try
	// breaking away from a hosting job first, where Windows permits it.
	f, e := os.OpenFile(filepath.Join(home, "game-launch.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if e != nil {
		release()
		toolError(e)
		return
	}
	fmt.Fprintf(f, "\n%s Starting %s; launcher PID %d\n", time.Now().Format(time.RFC3339), script, os.Getpid())
	makeCommand := func(flags uint32) *exec.Cmd {
		cmd := exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "cmd.exe"), "/d", "/c", script)
		cmd.Dir = root
		cmd.Stdout, cmd.Stderr = f, f
		cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: flags, HideWindow: true}
		return cmd
	}
	const detachedGroup = 0x00000008 | 0x00000200  // DETACHED_PROCESS | CREATE_NEW_PROCESS_GROUP
	cmd := makeCommand(detachedGroup | 0x01000000) // CREATE_BREAKAWAY_FROM_JOB
	e = cmd.Start()
	if e != nil && (errors.Is(e, syscall.ERROR_ACCESS_DENIED) || errors.Is(e, syscall.Errno(87))) {
		fmt.Fprintf(f, "Job breakaway unavailable: %v; retrying detached group\n", e)
		cmd = makeCommand(detachedGroup)
		e = cmd.Start()
	}
	if e != nil {
		f.Close()
		release()
		toolError(e)
		return
	}
	logf("Started %s (CMD PID %d); detached game process group", script, cmd.Process.Pid)
	go func() {
		defer release()
		e := cmd.Wait()
		code := -1
		if cmd.ProcessState != nil {
			code = cmd.ProcessState.ExitCode()
		}
		fmt.Fprintf(f, "\n%s CMD exit code %d; error: %v\n", time.Now().Format(time.RFC3339), code, e)
		f.Close()
		// A script may return before the game starts. Require several clear
		// observations before releasing the guard, including after game exit.
		clear := 0
		for clear < 3 {
			if running() == nil {
				clear++
			} else {
				clear = 0
			}
			if clear < 3 {
				time.Sleep(time.Second)
			}
		}
		logf("Game session ended: %s, CMD exit code %d; launcher remains ready (PID %d)", script, code, os.Getpid())
	}()

}

var editWindow, editField uintptr
var editDone, editSave bool
var editCallback = syscall.NewCallback(editProc)

func editProc(h, m, w, l uintptr) uintptr {
	switch m {
	case 0x10:
		editDone = true
		return 0
	case 0x111:
		switch w & 65535 {
		case 1:
			editSave = true
			editDone = true
		case 2:
			editDone = true
		}
		return 0
	case 0x2b:
		d := (*drawItem)(unsafe.Pointer(l))
		bg, fg := uintptr(themeControl), uintptr(themeText)
		if d.ID == 1 {
			bg, fg = themePink, themeInk
		}
		if d.State&1 != 0 {
			bg, fg = themeSelected, themeText
		}
		roundedColor(d.DC, d.Rect, bg)
		gc("SelectObject", d.DC, buttonFont)
		gc("SetBkMode", d.DC, 1)
		gc("SetTextColor", d.DC, fg)
		var buf [256]uint16
		n := call("GetWindowTextW", d.Window, uintptr(unsafe.Pointer(&buf[0])), 256)
		call("DrawTextW", d.DC, uintptr(unsafe.Pointer(&buf[0])), n, rp(&d.Rect), 0x825)
		if d.State&16 != 0 {
			r := d.Rect
			r.Left += 3
			r.Top += 3
			r.Right -= 3
			r.Bottom -= 3
			call("DrawFocusRect", d.DC, rp(&r))
		}
		return 1
	case 0x133, 0x138:
		gc("SetTextColor", w, themeText)
		gc("SetBkColor", w, themeBackground)
		return darkBrush
	}
	return call("DefWindowProcW", h, m, w, l)
}
func editText(title, body string) (string, bool) {
	inst, _, _ := kernel.NewProc("GetModuleHandleW").Call(0)
	name := ptr("LarpConfigEditor240")
	c := wc{Proc: editCallback, Instance: inst, Background: darkBrush, Name: name, Cursor: call("LoadCursorW", 0, 32512)}
	call("RegisterClassW", uintptr(unsafe.Pointer(&c)))
	x, y := startupPosition(760, 650)
	editDone = false
	editSave = false
	editWindow = call("CreateWindowExW", 1, name, ptr(title), 0x80c80000, x, y, 760, 650, hwnd, 0, inst, 0)
	if editWindow == 0 {
		return "", false
	}
	darkWindow(editWindow)
	child := func(class, txt string, style, x, y, w, h, id uintptr) uintptr {
		v := call("CreateWindowExW", 0, ptr(class), ptr(txt), style, x, y, w, h, editWindow, id, inst, 0)
		call("SendMessageW", v, 0x30, uiFont, 1)
		return v
	}
	child("STATIC", "Edit configuration text. Save creates a backup. Changes are not validated.", 0x50000000, 12, 12, 710, 25, 0)
	editField = child("EDIT", "", 0x50b11044, 12, 42, 716, 510, 0)
	if editField == 0 {
		call("DestroyWindow", editWindow)
		return "", false
	}
	call("SendMessageW", editField, 0xc5, 1048576, 0)
	call("SetWindowTextW", editField, ptr(strings.ReplaceAll(strings.ReplaceAll(body, "\r\n", "\n"), "\n", "\r\n")))
	child("BUTTON", "Save", 0x5001000b, 12, 563, 150, 32, 1)
	child("BUTTON", "Cancel", 0x5001000b, 174, 563, 150, 32, 2)
	call("EnableWindow", hwnd, 0)
	call("ShowWindow", editWindow, 5)
	call("SetForegroundWindow", editWindow)
	call("SetFocus", editField)
	for !editDone {
		var msg winMsg
		r := call("GetMessageW", uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			editSave = false
			break
		}
		call("TranslateMessage", uintptr(unsafe.Pointer(&msg)))
		call("DispatchMessageW", uintptr(unsafe.Pointer(&msg)))
	}
	n := call("GetWindowTextLengthW", editField)
	buf := make([]uint16, n+1)
	call("GetWindowTextW", editField, uintptr(unsafe.Pointer(&buf[0])), n+1)
	out := syscall.UTF16ToString(buf)
	call("DestroyWindow", editWindow)
	call("EnableWindow", hwnd, 1)
	call("SetForegroundWindow", hwnd)
	return out, editSave
}
func editConfig(rel string) {
	root, e := beginTool("Configuration editor")
	if e != nil {
		toolError(e)
		return
	}
	defer endTool()
	if rel == "data/settings.ini" {
		choices, err := settingsCandidates(root, safe)
		if err != nil {
			toolError(err)
			return
		}
		idx := 0
		if len(choices) > 1 {
			r := themedDialog(hwnd, ptr("Multiple settings profiles found. Select the profile you want to edit."), ptr("Select settings profile"), 0x34, choices)
			if r < 1000 || int(r-1000) >= len(choices) {
				return
			}
			idx = int(r - 1000)
		}
		rel = choices[idx]
	}
	if e = safe(root, rel); e != nil {
		toolError(e)
		return
	}
	path := filepath.Join(root, rel)
	old, e := os.ReadFile(path)
	exists := e == nil
	if os.IsNotExist(e) && rel == "controls.ini" {
		if e = safe(root, "controls.example.ini"); e == nil {
			old, e = os.ReadFile(filepath.Join(root, "controls.example.ini"))
		}
	}
	if e != nil {
		toolError(fmt.Errorf("Cannot open %s: %v. Launch Larp once to generate settings.", rel, e))
		return
	}
	if len(old) > 1048576 || !utf8.Valid(old) || strings.ContainsRune(string(old), 0) {
		toolError(fmt.Errorf("Unsupported text encoding or size"))
		return
	}
	var out string
	var ok bool
	if filepath.Ext(rel) == ".ini" {
		template := ""
		if rel == "controls.ini" && safe(root, "controls.example.ini") == nil {
			if b, err := os.ReadFile(filepath.Join(root, "controls.example.ini")); err == nil && len(b) <= 1048576 && utf8.Valid(b) {
				template = string(b)
			}
		}
		out, ok = structuredConfig(rel, string(old), template)
	} else {
		out, ok = editText(rel, string(old))
	}
	if !ok {
		return
	}
	if e = running(); e != nil {
		toolError(e)
		return
	}
	if e = safe(root, rel); e != nil {
		toolError(e)
		return
	}
	now, e := os.ReadFile(path)
	if (exists && (e != nil || string(now) != string(old))) || (!exists && !os.IsNotExist(e)) {
		toolError(fmt.Errorf("Configuration changed externally; reopen editor"))
		return
	}
	if exists && rel == launchScript {
		if _, e = archiveLaunch(root, backupRoot, "pre-edit"); e != nil {
			toolError(e)
			return
		}
	}
	if exists && rel != launchScript {
		backupRel := filepath.Join("ConfigurationBackups", filepath.Base(rel))
		if filepath.Base(rel) == "settings.ini" && filepath.Dir(rel) != "data" {
			backupRel = filepath.Join("ConfigurationBackups", "settings.ini", filepath.Base(filepath.Dir(rel)))
		}
		dir := filepath.Join(home, backupRel)
		if e = safe(home, backupRel); e != nil {
			toolError(e)
			return
		}
		if e = os.MkdirAll(dir, 0700); e != nil {
			toolError(e)
			return
		}
		backup := filepath.Join(dir, filepath.Base(rel)) + "." + time.Now().Format("20060102-150405.000000000") + ".bak"
		if e = os.WriteFile(backup, old, 0600); e != nil {
			toolError(e)
			return
		}
	}
	f, e := os.CreateTemp(filepath.Dir(path), ".larp-config-*")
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
	logf("Saved %s", rel)
}
