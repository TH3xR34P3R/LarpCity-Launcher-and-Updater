package main

import (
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
	if busy || choosing || dest == "" {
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
	root, e := beginTool("Game launcher")
	if e != nil {
		toolError(e)
		return
	}
	if e = safe(root, script); e == nil {
		var i os.FileInfo
		i, e = os.Stat(filepath.Join(root, script))
		if e == nil && !i.Mode().IsRegular() {
			e = fmt.Errorf("Launcher is not a regular file")
		}
	}
	if e != nil {
		endTool()
		toolError(e)
		return
	}
	cmd := exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "cmd.exe"), "/d", "/c", script)
	cmd.Dir = root
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x10}
	if e = cmd.Start(); e != nil {
		endTool()
		toolError(e)
		return
	}
	logf("Started %s; update operations paused until launcher exits", script)
	go func() {
		defer endTool()
		if e := cmd.Wait(); e != nil {
			logf("Launcher exited: %v", e)
		}
		logf("Launcher closed")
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
		bg, fg := uintptr(0x412328), uintptr(0xf2e2e8)
		if d.ID == 1 {
			bg, fg = 0x8c39ff, 0x2b1a1d
		}
		if d.State&1 != 0 {
			bg, fg = 0x76516a, 0xf2e2e8
		}
		fillRect(d.DC, d.Rect, bg)
		gc("SelectObject", d.DC, uiFont)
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
		gc("SetTextColor", w, 0xf2e2e8)
		gc("SetBkColor", w, 0x2b1a1d)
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
	out, ok := editText(rel, string(old))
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
		dir := filepath.Join(home, "ConfigurationBackups", filepath.Base(rel))
		if e = safe(home, filepath.Join("ConfigurationBackups", filepath.Base(rel))); e != nil {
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
