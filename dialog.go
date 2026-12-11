package main

import (
	"strings"
	"syscall"
	"unsafe"
)

var modalActive bool
var modal *modalState
var modalRegistered bool

type modalState struct {
	title, body string
	labels      []string
	codes       []uintptr
	buttons     []uintptr
	result      uintptr
	done        bool
	height      int32
	accent      uintptr
	choices     []string
	combo       uintptr
	selected    int
}
type paintStruct struct {
	DC           uintptr
	Erase        int32
	R            rect
	Restore, Inc int32
	Reserved     [32]byte
}
type winMsg struct {
	H       uintptr
	M       uint32
	W, L    uintptr
	Time    uint32
	X, Y    int32
	Private uint32
}

func rp(r *rect) uintptr { return uintptr(unsafe.Pointer(r)) }
func fillRect(dc uintptr, r rect, c uintptr) {
	b := gc("CreateSolidBrush", c)
	call("FillRect", dc, rp(&r), b)
	gc("DeleteObject", b)
}
func modalWnd(h, m, w, l uintptr) uintptr {
	s := modal
	if s == nil {
		return call("DefWindowProcW", h, m, w, l)
	}
	switch m {
	case 0x10:
		s.done = true
		return 0
	case 0x111:
		if w&65535 == 100 {
			return 0
		}
		i := int(w&65535) - 1
		if i >= 0 && i < len(s.codes) {
			if s.combo != 0 && i == 0 {
				s.selected = int(call("SendMessageW", s.combo, 0x147, 0, 0))
				if s.selected < 0 || s.selected >= len(s.choices) {
					return 0
				}
			}
			s.result = s.codes[i]
			s.done = true
		}
		return 0
	case 0xf:
		var p paintStruct
		dc := call("BeginPaint", h, uintptr(unsafe.Pointer(&p)))
		defer call("EndPaint", h, uintptr(unsafe.Pointer(&p)))
		fillRect(dc, rect{0, 0, 620, s.height}, 0x412328)
		fillRect(dc, rect{0, 0, 5, s.height}, s.accent)
		gc("SetBkMode", dc, 1)
		gc("SelectObject", dc, headingFont)
		gc("SetTextColor", dc, 0xf2e2e8)
		r := rect{24, 20, 596, 58}
		call("DrawTextW", dc, ptr(s.title), ^uintptr(0), rp(&r), 0x800)
		gc("SelectObject", dc, uiFont)
		r = rect{24, 68, 596, s.height - 75}
		if len(s.choices) > 0 {
			r.Top = 120
		}
		call("DrawTextW", dc, ptr(s.body), ^uintptr(0), rp(&r), 0x810)
		return 0
	case 0x2b:
		d := (*drawItem)(unsafe.Pointer(l))
		i := int(d.ID) - 1
		if i < 0 || i >= len(s.labels) {
			return 0
		}
		bg, fg := uintptr(0x412328), uintptr(0xf2e2e8)
		if i == 0 {
			bg, fg = s.accent, 0x2b1a1d
		}
		if d.State&1 != 0 {
			bg = 0x76516a
		}
		fillRect(d.DC, d.Rect, bg)
		gc("SelectObject", d.DC, uiFont)
		gc("SetBkMode", d.DC, 1)
		gc("SetTextColor", d.DC, fg)
		call("DrawTextW", d.DC, ptr(s.labels[i]), ^uintptr(0), rp(&d.Rect), 0x825)
		if d.State&16 != 0 {
			r := d.Rect
			r.Left += 3
			r.Top += 3
			r.Right -= 3
			r.Bottom -= 3
			call("DrawFocusRect", d.DC, rp(&r))
		}
		return 1
	}
	return call("DefWindowProcW", h, m, w, l)
}

var modalCallback = syscall.NewCallback(modalWnd)

func fromPtr(p uintptr) string {
	a := (*[32768]uint16)(unsafe.Pointer(p))
	i := 0
	for i < len(a) && a[i] != 0 {
		i++
	}
	return syscall.UTF16ToString(a[:i])
}
func themedMessage(owner, body, title, flags uintptr) uintptr {
	return themedDialog(owner, body, title, flags, nil)
}
func buildDropdown(owner uintptr, choices []string) int {
	r := themedDialog(owner, ptr("Older builds may not read newer saves. A save backup is required. Existing files not in the archive remain. Automatic checks will be paused after installation."), ptr("Select build / downgrade"), 0x34, choices)
	if r < 1000 {
		return -1
	}
	return int(r - 1000)
}
func themedDialog(owner, body, title, flags uintptr, choices []string) uintptr {
	fallback := func() uintptr {
		if len(choices) > 0 {
			return 0
		}
		return call("MessageBoxW", owner, body, title, flags)
	}
	if modalActive {
		return fallback()
	}
	s := &modalState{title: fromPtr(title), body: fromPtr(body), labels: []string{"OK"}, codes: []uintptr{1}, result: 1, accent: 0x8c39ff}
	if flags&0xf0 == 0x30 {
		s.accent = 0x61cfff
	}
	switch flags & 15 {
	case 4:
		s.labels = []string{"Restore saves", "Cancel"}
		if s.title == "DLSS Nexus download complete" {
			s.labels = []string{"Run DLSS Nexus", "Not now"}
		}
		if s.title == "DLSS confirmation" {
			s.labels = []string{"Continue", "Cancel"}
		}
		if s.title == "Shader cache cleanup" {
			s.labels = []string{"Clean caches", "Cancel"}
		}
		s.codes = []uintptr{6, 7}
		s.result = 7
	case 3:
		s.result = 2
		s.codes = []uintptr{6, 7, 2}
		if s.title == "Larpcity update approval" {
			s.labels = []string{"Install update", "Skip release", "Remind me later"}
			s.body = s.body[:len(s.body)-len("\n\nYes: Install update\nNo: Skip this release\nCancel: Remind me in 30 minutes")]
		} else if s.title == "Cache task in progress" {
			s.labels = []string{"Exit when finished", "Cancel task & exit", "Keep current choice"}
		} else if s.title == "Operation in progress" {
			s.labels = []string{"Exit when finished", "Stay open", "Keep current choice"}
		} else if s.title == "Select older build" {
			s.labels = []string{"Install build", "Next older build", "Cancel"}
		} else {
			s.labels = []string{"Minimise to tray", "Exit fully", "Keep open"}
			s.body = "Minimise to keep checking for updates, exit to stop background checks, or keep the window open."
		}
	}
	if len(choices) > 0 {
		s.choices = choices
		s.labels = []string{"Install selected build", "Cancel"}
		if strings.HasPrefix(s.title, "DLSS") {
			s.labels[0] = "Continue"
		}
		if s.title == "Restore launch.ps1" {
			s.labels[0] = "Select backup"
		}
		s.codes = []uintptr{6, 7}
		s.result = 7
		s.selected = -1
	}
	inst, _, _ := kernel.NewProc("GetModuleHandleW").Call(0)
	if !modalRegistered {
		c := wc{Proc: modalCallback, Instance: inst, Icon: appIcon(), Cursor: call("LoadCursorW", 0, 32512), Background: darkBrush, Name: ptr("LarpUpdaterDialog")}
		modalRegistered = call("RegisterClassW", uintptr(unsafe.Pointer(&c))) != 0
	}
	if !modalRegistered {
		return fallback()
	}
	modal = s
	modalActive = true
	defer func() { modal = nil; modalActive = false }()
	dc := call("GetDC", owner)
	old := gc("SelectObject", dc, uiFont)
	r := rect{0, 0, 572, 0}
	call("DrawTextW", dc, ptr(s.body), ^uintptr(0), rp(&r), 0xc10)
	gc("SelectObject", dc, old)
	call("ReleaseDC", owner, dc)
	s.height = r.Bottom + 155
	if len(choices) > 0 {
		s.height += 52
	}
	if s.height < 225 {
		s.height = 225
	}
	wr := rect{0, 0, 620, s.height}
	call("AdjustWindowRectEx", rp(&wr), 0x80c80000, 0, 1)
	var pr rect
	call("GetWindowRect", owner, rp(&pr))
	ww, hh := wr.Right-wr.Left, wr.Bottom-wr.Top
	h := call("CreateWindowExW", 1, ptr("LarpUpdaterDialog"), ptr("Larpcity Launcher & Updater"), 0x80c80000, uintptr(pr.Left+(pr.Right-pr.Left-ww)/2), uintptr(pr.Top+(pr.Bottom-pr.Top-hh)/2), uintptr(ww), uintptr(hh), owner, 0, inst, 0)
	if h == 0 {
		return fallback()
	}
	dark := uint32(1)
	syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute").Call(h, 20, uintptr(unsafe.Pointer(&dark)), 4)
	if len(choices) > 0 {
		s.combo = call("CreateWindowExW", 0, ptr("COMBOBOX"), ptr(""), 0x50210203, 24, 70, 572, 300, h, 100, inst, 0)
		if s.combo == 0 {
			call("DestroyWindow", h)
			return 0
		}
		call("SendMessageW", s.combo, 0x30, uiFont, 1)
		for _, choice := range choices {
			if int(call("SendMessageW", s.combo, 0x143, 0, ptr(choice))) < 0 {
				call("DestroyWindow", h)
				return 0
			}
		}
		call("SendMessageW", s.combo, 0x14e, 0, 0)
	}
	for i, label := range s.labels {
		b := call("CreateWindowExW", 0, ptr("BUTTON"), ptr(label), 0x5001000b, uintptr(596-len(s.labels)*190+i*190), uintptr(s.height-54), 180, 36, h, uintptr(i+1), inst, 0)
		if b == 0 {
			call("DestroyWindow", h)
			return fallback()
		}
		s.buttons = append(s.buttons, b)
		call("SendMessageW", b, 0x30, uiFont, 1)
	}
	wasEnabled := call("IsWindowEnabled", owner)
	call("EnableWindow", owner, 0)
	call("ShowWindow", h, 5)
	// Raise the owned modal after disabling its owner, then activate it.
	call("SetWindowPos", h, 0, 0, 0, 0, 0, 0x0001|0x0002|0x0040)
	call("BringWindowToTop", h)
	call("SetForegroundWindow", h)
	call("SetActiveWindow", h)
	call("SetFocus", s.buttons[len(s.buttons)-1])
	var msg winMsg
	for !s.done {
		n := int32(call("GetMessageW", uintptr(unsafe.Pointer(&msg)), 0, 0, 0))
		if n <= 0 {
			if n == 0 {
				call("PostQuitMessage", msg.W)
			}
			break
		}
		if msg.M == 0x100 && s.combo != 0 {
			if msg.W == 9 {
				if call("IsDialogMessageW", h, uintptr(unsafe.Pointer(&msg))) != 0 {
					continue
				}
			}
		}
		if msg.M == 0x100 && s.combo == 0 {
			switch msg.W {
			case 27:
				s.done = true
				continue
			case 9:
				for i, b := range s.buttons {
					if call("GetFocus") == b {
						call("SetFocus", s.buttons[(i+1)%len(s.buttons)])
						break
					}
				}
				continue
			case 13:
				for i, b := range s.buttons {
					if call("GetFocus") == b {
						s.result = s.codes[i]
						s.done = true
						break
					}
				}
				continue
			}
		}
		call("TranslateMessage", uintptr(unsafe.Pointer(&msg)))
		call("DispatchMessageW", uintptr(unsafe.Pointer(&msg)))
	}
	if wasEnabled != 0 {
		call("EnableWindow", owner, 1)
	}
	call("DestroyWindow", h)
	if wasEnabled != 0 && call("IsWindowVisible", owner) != 0 {
		call("SetActiveWindow", owner)
	}
	if len(choices) > 0 {
		if s.result == 6 && s.selected >= 0 {
			return uintptr(1000 + s.selected)
		}
		return 0
	}
	return s.result
}
