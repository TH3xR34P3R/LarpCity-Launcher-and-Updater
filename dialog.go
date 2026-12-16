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
	window      uintptr
	accent      uintptr
	choices     []string
	combo       uintptr
	selected    int
	popup       []uintptr
	page        int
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
		id := int(w & 65535)
		if id == 100 {
			if len(s.popup) > 0 {
				s.closeChoices()
				call("SetFocus", s.combo)
			} else {
				s.openChoices(h, s.selected/7*7)
			}
			return 0
		}
		if id >= 3000 && id <= 3901 {
			if len(s.popup) == 0 {
				return 0
			}
			if id == 3900 {
				s.openChoices(h, s.page-7)
				return 0
			}
			if id == 3901 {
				s.openChoices(h, s.page+7)
				return 0
			}
			n := s.page + id - 3000
			if n >= 0 && n < len(s.choices) {
				s.selected = n
				call("SetWindowTextW", s.combo, ptr(s.choices[n]))
			}
			s.closeChoices()
			call("SetFocus", s.combo)
			return 0
		}
		i := id - 1
		if i >= 0 && i < len(s.codes) {
			if len(s.popup) > 0 {
				s.closeChoices()
				return 0
			}
			if s.combo != 0 && i == 0 && (s.selected < 0 || s.selected >= len(s.choices)) {
				return 0
			}
			s.result = s.codes[i]
			s.done = true
		}
		return 0
	case 0x14: // WM_ERASEBKGND: WM_PAINT owns the entire background.
		return 1
	case 0xf:
		var p paintStruct
		dc := call("BeginPaint", h, uintptr(unsafe.Pointer(&p)))
		defer call("EndPaint", h, uintptr(unsafe.Pointer(&p)))
		var client rect
		call("GetClientRect", h, rp(&client))
		fillRect(dc, client, themeControl)
		fillRect(dc, rect{0, 0, 5, s.height}, s.accent)
		gc("SetBkMode", dc, 1)
		gc("SelectObject", dc, headingFont)
		gc("SetTextColor", dc, themeText)
		r := rect{24, 20, 596, 58}
		call("DrawTextW", dc, ptr(s.title), ^uintptr(0), rp(&r), 0x800)
		gc("SelectObject", dc, uiFont)
		r = rect{24, 68, 596, s.height - 75}
		if len(s.choices) > 0 {
			r.Top = 120
		}
		if len(s.popup) == 0 {
			call("DrawTextW", dc, ptr(s.body), ^uintptr(0), rp(&r), 0x810)
		}
		return 0
	case 0x134, 0x133, 0x138:
		gc("SetTextColor", w, themeText)
		gc("SetBkColor", w, themeControl)
		return buttonBrush
	case 0x2b:
		if l == 0 {
			return 0
		}
		d := (*drawItem)(unsafe.Pointer(l))
		if d.ID == 100 || d.ID >= 3000 && d.ID <= 3901 {
			bg, fg := uintptr(themePanel), uintptr(themeText)
			if d.ID >= 3000 && d.ID < 3900 && s.page+int(d.ID)-3000 == s.selected {
				bg, fg = themeCyan, themeInk
			}
			roundedColor(d.DC, d.Rect, bg)
			gc("SelectObject", d.DC, buttonFont)
			gc("SetBkMode", d.DC, 1)
			gc("SetTextColor", d.DC, fg)
			r := d.Rect
			r.Left += 8
			r.Right -= 8
			flags := uintptr(0x8825)
			if d.ID == 100 {
				r.Right -= 22
				flags = 0x8824
			}
			call("DrawTextW", d.DC, ptr(windowText(d.Window)), ^uintptr(0), rp(&r), flags)
			if d.ID == 100 {
				arrow := d.Rect
				arrow.Left = arrow.Right - 24
				gc("SetTextColor", d.DC, themeCyan)
				call("DrawTextW", d.DC, ptr("⌄"), ^uintptr(0), rp(&arrow), 0x25)
			}
			if d.State&16 != 0 {
				themedFocus(d.DC, d.Rect, fg)
			}
			return 1
		}
		i := int(d.ID) - 1
		if i < 0 || i >= len(s.labels) {
			return 0
		}
		bg, fg := uintptr(themeControl), uintptr(themeText)
		if i == 0 {
			bg, fg = s.accent, themeInk
		}
		if d.State&1 != 0 {
			bg = themeSelected
		}
		fillRect(d.DC, d.Rect, themeControl)
		b := gc("CreateSolidBrush", bg)
		old := gc("SelectObject", d.DC, b)
		pen := gc("SelectObject", d.DC, gc("GetStockObject", 8))
		gc("RoundRect", d.DC, uintptr(d.Rect.Left), uintptr(d.Rect.Top), uintptr(d.Rect.Right), uintptr(d.Rect.Bottom), 12, 12)
		gc("SelectObject", d.DC, pen)
		gc("SelectObject", d.DC, old)
		gc("DeleteObject", b)
		gc("SelectObject", d.DC, buttonFont)
		gc("SetBkMode", d.DC, 1)
		gc("SetTextColor", d.DC, fg)
		call("DrawTextW", d.DC, ptr(s.labels[i]), ^uintptr(0), rp(&d.Rect), 0x825)
		if d.State&16 != 0 {
			r := d.Rect
			r.Left += 3
			r.Top += 3
			r.Right -= 3
			r.Bottom -= 3
			themedFocus(d.DC, r, fg)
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
	r := themedDialog(owner, ptr("Install from the source shown for the selected build. Older builds may not read newer saves. Installation requires a save backup and pauses automatic checks."), ptr("Select build / downgrade"), 0x34, choices)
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
	s := &modalState{title: fromPtr(title), body: fromPtr(body), labels: []string{"OK"}, codes: []uintptr{1}, result: 1, accent: themePink}
	if flags&0xf0 == 0x30 {
		s.accent = themeWarning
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
		if s.title == "Configuration settings" || s.title == "Configuration value" {
			s.labels[0] = "Select"
		}
		if s.title == "Select settings profile" {
			s.labels[0] = "Edit profile"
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
		if s.height < 382 {
			s.height = 382
		}
	}
	if s.height < 225 {
		s.height = 225
	}
	wr := rect{0, 0, 620, s.height}
	call("AdjustWindowRectEx", rp(&wr), 0x82c80000, 0, 1)
	var pr rect
	call("GetWindowRect", owner, rp(&pr))
	ww, hh := wr.Right-wr.Left, wr.Bottom-wr.Top
	h := call("CreateWindowExW", 1, ptr("LarpUpdaterDialog"), ptr("Larpcity Launcher & Updater"), 0x82c80000, uintptr(pr.Left+(pr.Right-pr.Left-ww)/2), uintptr(pr.Top+(pr.Bottom-pr.Top-hh)/2), uintptr(ww), uintptr(hh), owner, 0, inst, 0)
	if h == 0 {
		return fallback()
	}
	s.window = h
	darkWindow(h)
	if len(choices) > 0 {
		s.selected = 0
		s.combo = call("CreateWindowExW", 0, ptr("BUTTON"), ptr(choices[0]), 0x5001000b, 24, 70, 572, 30, h, 100, inst, 0)
		if s.combo == 0 {
			call("DestroyWindow", h)
			return 0
		}
		call("SendMessageW", s.combo, 0x30, uiFont, 1)
		roundControl(s.combo)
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
			focus := call("GetFocus")
			if msg.W == 27 {
				if len(s.popup) > 0 {
					s.closeChoices()
					call("SetFocus", s.combo)
				} else {
					s.done = true
				}
				continue
			}
			controls := append([]uintptr{s.combo}, s.buttons...)
			if len(s.popup) > 0 {
				controls = s.popup
			}
			if msg.W == 9 || msg.W == 38 || msg.W == 40 {
				if focus == s.combo && msg.W != 9 {
					s.openChoices(h, s.selected/7*7)
					continue
				}
				delta := 1
				if msg.W == 38 || msg.W == 9 && call("GetKeyState", 16)&0x8000 != 0 {
					delta = -1
				}
				for i, b := range controls {
					if b == focus {
						call("SetFocus", controls[(i+delta+len(controls))%len(controls)])
						break
					}
				}
				continue
			}
			if msg.W == 13 {
				call("SendMessageW", focus, 0xf5, 0, 0)
				continue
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

func (s *modalState) closeChoices() {
	rows := s.popup
	s.popup = nil
	destroyDropdownRows(rows)
	for _, b := range s.buttons {
		call("ShowWindow", b, 5)
	}
	s.repaintChoices()
}

// Repaint the parent and surviving children after changing overlapping controls.
func (s *modalState) repaintChoices() {
	repaintDropdownSurface(s.window)
}
func (s *modalState) openChoices(h uintptr, page int) {
	s.closeChoices()
	if page < 0 || page >= len(s.choices) {
		return
	}
	s.page = page
	inst, _, _ := kernel.NewProc("GetModuleHandleW").Call(0)
	y := 102
	add := func(label string, id int) {
		b := call("CreateWindowExW", 0, ptr("BUTTON"), ptr(label), 0x5001000b, 24, uintptr(y), 572, 30, h, uintptr(id), inst, 0)
		if b != 0 {
			call("SendMessageW", b, 0x30, uiFont, 1)
			roundControl(b)
			call("SetWindowPos", b, 0, 0, 0, 0, 0, 0x13)
			s.popup = append(s.popup, b)
		}
		y += 30
	}
	for _, b := range s.buttons {
		call("ShowWindow", b, 0)
	}
	if page > 0 {
		add("↑ Previous choices", 3900)
	}
	end := page + 7
	if end > len(s.choices) {
		end = len(s.choices)
	}
	for i := page; i < end; i++ {
		add(s.choices[i], 3000+i-page)
	}
	if end < len(s.choices) {
		add("↓ More choices", 3901)
	}
	if len(s.popup) > 0 {
		call("SetFocus", s.popup[0])
		s.repaintChoices()
	} else {
		s.closeChoices()
	}
}
