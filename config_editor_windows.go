package main

import (
	"math"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

type configPanel struct {
	maxOffset                                 int
	customEdit                                int
	sliders                                   map[uintptr]uintptr
	scroll, searchLabel, clear                uintptr
	popup                                     []uintptr
	popupIndex, popupPage                     int
	dragging                                  bool
	comboIDs                                  map[uintptr]int
	h, search, info, title, subtitle, section uintptr
	tabs                                      []uintptr
	sections                                  []string
	selected                                  string
	headings                                  map[uintptr]bool
	entries                                   []configEntry
	values                                    []string
	rows                                      []uintptr
	fields                                    []uintptr
	visible                                   []int
	offset                                    int
	done                                      bool
	action                                    int
	inst                                      uintptr
}

var panelLayout bool
var cp *configPanel
var cpCallback = syscall.NewCallback(configPanelProc)

func windowText(h uintptr) string {
	n := call("GetWindowTextLengthW", h)
	b := make([]uint16, n+1)
	call("GetWindowTextW", h, uintptr(unsafe.Pointer(&b[0])), n+1)
	return syscall.UTF16ToString(b)
}
func (p *configPanel) child(class, text string, style, x, y, w, h, id uintptr) uintptr {
	v := call("CreateWindowExW", 0, ptr(class), ptr(text), style, x, y, w, h, p.h, id, p.inst, 0)
	call("SendMessageW", v, 0x30, uiFont, 1)
	return v
}
func (p *configPanel) collect() {
	for j, h := range p.fields {
		if h == 0 {
			continue
		}
		i := p.visible[p.offset+j]
		e := p.entries[i]
		if len(e.choices) > 0 && p.customEdit != i+1 {
			// Custom selector commits directly to staged values.
		} else {
			p.values[i] = windowText(h)
		}
	}
}
func (p *configPanel) layout(filter bool) {
	if panelLayout {
		return
	}
	panelLayout = true
	defer func() { panelLayout = false }()
	p.collect()
	p.closePopup()
	call("SendMessageW", p.h, 0xb, 0, 0)
	defer func() { call("SendMessageW", p.h, 0xb, 1, 0); repaintDropdownSurface(p.h) }()
	for _, h := range p.rows {
		call("DestroyWindow", h)
	}
	p.rows = nil
	p.headings = map[uintptr]bool{}
	p.comboIDs = map[uintptr]int{}
	p.sliders = map[uintptr]uintptr{}
	p.fields = nil
	if filter {
		p.offset = 0
		p.visible = nil
		q := strings.ToLower(windowText(p.search))
		for i, e := range p.entries {
			if (p.selected == "All settings" || configSection(e.label) == p.selected) && strings.Contains(strings.ToLower(e.label+" "+e.desc), q) {
				p.visible = append(p.visible, i)
			}
		}
	}
	var r rect
	call("GetClientRect", p.h, rp(&r))
	width, height := int(r.Right), int(r.Bottom)
	p.maxOffset = len(p.visible) - 1
	if p.maxOffset < 0 {
		p.maxOffset = 0
	}
	if p.offset < 0 {
		p.offset = 0
	}
	if p.offset > p.maxOffset {
		p.offset = p.maxOffset
	}
	y := 150
	section := "\x00"
	for j := 0; p.offset+j < len(p.visible); j++ {
		i := p.visible[p.offset+j]
		e := p.entries[i]
		group, key := configSection(e.label), configLabel(e.label)
		if strings.HasSuffix(windowText(p.subtitle), "controls.ini") && key == "Enabled" {
			key = "Mouse and keyboard"
		}
		extra := 0
		if group != section {
			extra = 30
		}
		descWidth := width - 72
		dh := descriptionHeight(p.h, e.desc, descWidth)
		rowHeight := 40 + dh
		if j > 0 && y+rowHeight+extra > height-76 {
			break
		}
		if extra != 0 {
			section = group
			h := p.child("STATIC", strings.ToUpper(group), 0x50000000, 24, uintptr(y), uintptr(width-64), 24, 0)
			p.headings[h] = true
			call("SendMessageW", h, 0x30, sectionFont, 1)
			p.rows = append(p.rows, h)
			y += 30
		}
		label := p.child("STATIC", key, 0x50000000, 24, uintptr(y), uintptr(width/2-40), 24, 0)
		p.rows = append(p.rows, label)
		var h uintptr
		if len(e.choices) > 0 && p.customEdit != i+1 {
			id := uintptr(100 + j)
			p.comboIDs[id] = i
			h = p.child("BUTTON", choiceLabel(e, p.values[i]), 0x5001000b, uintptr(width/2), uintptr(y), uintptr(width/2-42), 30, id)
			roundControl(h)
		} else {
			ew := width/2 - 42
			if e.sensitivity {
				ew = 85
			}
			if p.customEdit == i+1 {
				ew = width/2 - 160
				b := p.child("BUTTON", "Presets", 0x5001000b, uintptr(width/2), uintptr(y), 108, 28, 2900)
				roundControl(b)
				p.rows = append(p.rows, b)
			}
			display := p.values[i]
			if e.sensitivity {
				if n, err := strconv.ParseFloat(display, 64); err == nil && !math.IsNaN(n) && !math.IsInf(n, 0) && math.Abs(n*100-math.Round(n*100)) < 1e-9 {
					display = strconv.FormatFloat(n, 'f', 2, 64)
				}
			}
			h = p.child("EDIT", display, 0x50010080, uintptr(width-42-ew), uintptr(y), uintptr(ew), 28, uintptr(100+j))
			call("SendMessageW", h, 0xd3, 3, 8|(8<<16))
			if e.sensitivity {
				tr := p.child("LarpcitySensitivity2615", "", 0x50010000, uintptr(width/2), uintptr(y), uintptr(width/2-140), 28, uintptr(500+j))
				p.sliders[tr] = h
				p.rows = append(p.rows, tr)
			}
		}
		p.fields = append(p.fields, h)
		p.rows = append(p.rows, h)
		var d uintptr
		available := height - 76 - y - 34
		if dh > available {
			if available < 24 {
				available = 24
			}
			d = p.child("EDIT", e.desc, 0x50200844, 24, uintptr(y+34), uintptr(descWidth), uintptr(available), 0)
		} else {
			d = p.child("STATIC", e.desc, 0x50000080, 24, uintptr(y+34), uintptr(descWidth), uintptr(dh), 0)
		}
		p.rows = append(p.rows, d)
		if len(e.choices) == 0 || p.customEdit == i+1 {
			roundControl(h)
		}
		y += rowHeight
	}
	// Allow the final rows to be reached even when section headings consume space.
	p.maxOffset = len(p.visible) - 1
	if p.maxOffset < 0 {
		p.maxOffset = 0
	}
	call("MoveWindow", p.scroll, uintptr(width-22), 150, 14, uintptr(height-226), 0)
	call("InvalidateRect", p.scroll, 0, 0)
	call("SetWindowTextW", p.info, ptr("Changes are backed up before saving. Documented defaults only."))
	for id, x := range map[uintptr]int{1: width - 142, 2: width - 270, 3: 24, 4: 152, 6: 280} {
		h := call("GetDlgItem", p.h, id)
		call("MoveWindow", h, uintptr(x), uintptr(height-42), 120, 32, 1)
	}
	call("MoveWindow", p.title, 24, 12, uintptr(width-48), 32, 1)
	call("MoveWindow", p.subtitle, 24, 46, uintptr(width-48), 22, 1)
	call("MoveWindow", p.searchLabel, 24, 74, 150, 28, 1)
	call("MoveWindow", p.search, 176, 74, uintptr(width-246), 28, 1)
	call("MoveWindow", p.clear, uintptr(width-64), 74, 40, 28, 1)
	roundControl(p.clear)
	roundControl(p.search)
	call("InvalidateRect", p.search, 0, 1)
	for i, h := range p.tabs {
		tw := (width - 48) / len(p.tabs)
		call("MoveWindow", h, uintptr(24+i*tw), 110, uintptr(tw-4), 30, 1)
		call("InvalidateRect", h, 0, 1)
	}
	call("MoveWindow", p.info, 24, uintptr(height-70), uintptr(width-48), 24, 1)
	call("InvalidateRect", p.h, 0, 1)

}
func configPanelProc(h, m, w, l uintptr) uintptr {
	p := cp
	if p == nil || p.h == 0 {
		return call("DefWindowProcW", h, m, w, l)
	}
	switch m {
	case 0x10:
		p.done = true
		return 0
	case 5:
		if p.search != 0 && p.info != 0 {
			p.layout(false)
		}
		return 0
	case 0x115:
		p.collect()
		p.fields = nil
		switch w & 65535 {
		case 0:
			p.offset--
		case 1:
			p.offset++
		case 2:
			p.offset -= 4
		case 3:
			p.offset += 4
		case 4, 5:
			p.offset = int(w >> 16)
		case 6:
			p.offset = 0
		case 7:
			p.offset = p.maxOffset
		}
		p.layout(false)
		return 0
	case 0x20a:
		oldOffset := p.offset
		p.collect()
		if int16(w>>16) < 0 {
			if p.offset < p.maxOffset {
				p.offset++
			}
		} else if p.offset > 0 {
			p.offset--
		}
		if oldOffset == p.offset {
			return 0
		}
		p.fields = nil
		p.layout(false)
		return 0
	case 0x111:
		if panelLayout {
			return 0
		}
		id := w & 65535
		if w>>16 == 0x300 {
			for tr, ed := range p.sliders {
				if ed == l {
					call("InvalidateRect", tr, 0, 0)
					return 0
				}
			}
		}
		if id == 10 && w>>16 == 0x300 {
			p.layout(true)
			return 0
		}
		if id == 2900 {
			p.collect()
			p.fields = nil
			p.customEdit = 0
			p.layout(false)
			return 0
		}
		if id == 11 {
			call("SetWindowTextW", p.search, ptr(""))
			return 0
		}
		if id >= 3000 && id < 4000 && len(p.popup) > 0 {
			p.choosePopup(id)
			return 0
		}
		if i, ok := p.comboIDs[id]; ok && w>>16 == 0 {
			if len(p.popup) > 0 && p.popupIndex == i {
				p.closePopup()
				return 0
			}
			p.collect()
			p.openPopup(i, call("GetDlgItem", p.h, id), 0)
			return 0
		}
		if id >= 1000 && int(id-1000) < len(p.sections) {
			p.selected = p.sections[id-1000]
			p.layout(true)
			return 0
		}
		switch id {
		case 1, 2, 3:
			p.collect()
			p.action = int(id)
			p.done = true
		case 6:
			p.collect()
			p.customEdit = 0
			for i, e := range p.entries {
				p.values[i] = e.value
			}
			p.fields = nil
			p.layout(false)
		case 4:
			p.collect()
			p.customEdit = 0
			p.fields = nil
			for i, e := range p.entries {
				for _, v := range e.choices {
					if v == "default" {
						p.values[i] = v
						break
					}
				}
			}
			p.layout(false)
		}
		return 0
	case 0x2c:
		a := (*[6]uint32)(unsafe.Pointer(l))
		a[3] = 28
		return 1
	case 0x2b:
		d := (*drawItem)(unsafe.Pointer(l))
		label := ""
		bg := uintptr(themePanel)
		fg := uintptr(themeText)
		if d.Type == 3 {
			i, ok := p.comboIDs[uintptr(d.ID)]
			if !ok {
				return 0
			}
			if d.Item != 0xffffffff && int(d.Item) < len(p.entries[i].choices) {
				label = choiceLabel(p.entries[i], p.entries[i].choices[d.Item])
			}
			if d.State&1 != 0 {
				bg = themeSelected
			}
		} else if d.Type == 4 {
			label = windowText(d.Window)
			if d.ID >= 3000 && d.ID < 4000 && len(p.popup) > 0 {
				n := p.popupPage + int(d.ID) - 3000
				if d.ID < 3900 && n < len(popupChoices(p.entries[p.popupIndex])) && popupChoices(p.entries[p.popupIndex])[n] == p.values[p.popupIndex] {
					bg = themeCyan
					fg = themeInk
				}
			}
			if d.ID == 1 {
				bg = themePink
				fg = themeInk
			}
			if d.ID >= 1000 && int(d.ID-1000) < len(p.sections) && p.sections[d.ID-1000] == p.selected {
				bg = themeCyan
				fg = themeInk
			}
		} else {
			return 0
		}
		if d.Type == 4 {
			roundedColor(d.DC, d.Rect, bg)
		} else {
			fillRect(d.DC, d.Rect, bg)
		}
		gc("SetBkMode", d.DC, 1)
		gc("SetTextColor", d.DC, fg)
		gc("SelectObject", d.DC, buttonFont)
		r := d.Rect
		r.Left += 8
		r.Right -= 8
		if _, ok := p.comboIDs[uintptr(d.ID)]; ok {
			r.Right -= 22
			call("DrawTextW", d.DC, ptr(label), ^uintptr(0), rp(&r), 0x8824)
			arrow := d.Rect
			arrow.Left = arrow.Right - 24
			gc("SetTextColor", d.DC, themeCyan)
			call("DrawTextW", d.DC, ptr("⌄"), ^uintptr(0), rp(&arrow), 0x25)
		} else {
			call("DrawTextW", d.DC, ptr(label), ^uintptr(0), rp(&r), 0x8825)
		}
		if d.State&16 != 0 {
			themedFocus(d.DC, d.Rect, fg)
		}
		return 1
	case 0x133, 0x138, 0x134:
		if m == 0x133 || m == 0x134 {
			gc("SetTextColor", w, themeText)
			gc("SetBkColor", w, themeControl)
			return buttonBrush
		}
		gc("SetTextColor", w, themeText)
		if p.headings[l] {
			gc("SetTextColor", w, themeCyan)
		}
		if l == p.section {
			gc("SetTextColor", w, themeCyan)
		}
		gc("SetBkColor", w, themeBackground)
		return darkBrush
	case 0x24:
		a := (*[10]int32)(unsafe.Pointer(l))
		a[6] = 850
		a[7] = 680
		return 0
	}
	return call("DefWindowProcW", h, m, w, l)
}
func structuredConfig(rel, original, template string) (string, bool) {
	p := &configPanel{entries: parseConfig(original, filepath.Base(rel))}
	if filepath.Base(rel) == "controls.ini" {
		p.entries = mergeControlEntries(original, template)
	}
	if len(p.entries) == 0 {
		return editText(rel, original)
	}
	for _, e := range p.entries {
		p.values = append(p.values, e.value)
	}
	cp = p
	defer func() { cp = nil }()
	p.inst, _, _ = kernel.NewProc("GetModuleHandleW").Call(0)
	name := ptr("LarpcityConfigPanel268")
	c := wc{Proc: cpCallback, Instance: p.inst, Background: darkBrush, Name: name, Cursor: call("LoadCursorW", 0, 32512)}
	call("RegisterClassW", uintptr(unsafe.Pointer(&c)))
	x, y := startupPosition(850, 680)
	p.h = call("CreateWindowExW", 0x02000001, name, ptr(rel+" — Configuration"), 0x82cf0000, x, y, 850, 680, hwnd, 0, p.inst, 0)
	if p.h == 0 {
		return original, false
	}
	darkWindow(p.h)
	title := strings.TrimSuffix(filepath.Base(rel), ".ini")
	p.title = p.child("STATIC", "Larpcity "+configLabel(title), 0x50000000, 24, 14, 700, 32, 0)
	call("SendMessageW", p.title, 0x30, headingFont, 1)
	p.subtitle = p.child("STATIC", rel, 0x50000000, 24, 49, 700, 24, 0)

	p.sections = []string{"All settings"}
	seen := map[string]bool{}
	for _, e := range p.entries {
		sec := configSection(e.label)
		if sec != "General" && !seen[sec] && len(p.sections) < 5 {
			p.sections = append(p.sections, sec)
			seen[sec] = true
		}
	}
	p.selected = p.sections[0]
	if len(p.sections) > 1 {
		p.selected = p.sections[0]
	}
	for i, sec := range p.sections {
		p.tabs = append(p.tabs, p.child("BUTTON", sec, 0x5001000b, 0, 0, 100, 30, uintptr(1000+i)))
	}
	p.searchLabel = p.child("STATIC", "⌕ Search "+title, 0x50000200, 24, 74, 150, 28, 0)
	p.clear = p.child("BUTTON", "×", 0x5001000b, 0, 0, 40, 28, 11)
	registerConfigScroll(p.inst)
	registerSensitivity(p.inst)
	p.scroll = p.child("LarpcityScroll2611", "", 0x50000000, 0, 0, 12, 100, 0)
	p.search = p.child("EDIT", "", 0x50010080, 16, 12, 780, 28, 10)
	call("SendMessageW", p.search, 0x1501, 1, ptr("Search "+title+"..."))
	call("SendMessageW", p.search, 0xd3, 3, 8|(8<<16))
	p.info = p.child("STATIC", "", 0x50000000, 16, 44, 780, 24, 0)
	for i, s := range []string{"Save changes", "Cancel", "Advanced INI", "Reset defaults", "", "Discard edits"} {
		if s == "" {
			continue
		}
		p.child("BUTTON", s, 0x5001000b, 0, 0, 116, 32, uintptr(i+1))
	}
	syscall.NewLazyDLL("comctl32.dll").NewProc("InitCommonControls").Call()
	p.layout(true)
	call("EnableWindow", hwnd, 0)
	call("ShowWindow", p.h, 5)
	call("SetForegroundWindow", p.h)
	call("SetFocus", p.tabs[0])
	for !p.done {
		var msg winMsg
		r := call("GetMessageW", uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			p.action = 0
			break
		}
		if len(p.popup) > 0 && (msg.M == 0x201 || msg.M == 0x204 || msg.M == 0xa1) {
			inside := false
			for _, ph := range p.popup {
				if msg.H == ph {
					inside = true
				}
			}
			if !inside {
				same := false
				for id, i := range p.comboIDs {
					if i == p.popupIndex && msg.H == call("GetDlgItem", p.h, id) {
						same = true
					}
				}
				if !same {
					p.closePopup()
				}
			}
		}
		if msg.M == 0x100 && msg.W == 27 && len(p.popup) > 0 {
			p.closePopup()
			continue
		}
		if msg.M == 0x20a && msg.H != p.h && call("IsChild", p.h, msg.H) != 0 {
			configPanelProc(p.h, uintptr(msg.M), msg.W, msg.L)
			continue
		}
		call("TranslateMessage", uintptr(unsafe.Pointer(&msg)))
		call("DispatchMessageW", uintptr(unsafe.Pointer(&msg)))
	}
	call("DestroyWindow", p.h)
	call("EnableWindow", hwnd, 1)
	call("SetForegroundWindow", hwnd)
	if p.action != 1 && p.action != 3 {
		return original, false
	}
	body := original
	for i, e := range p.entries {
		v := p.values[i]
		if v == e.value {
			continue
		}
		if !validAdvanced(e, v) || strings.ContainsAny(v, "\r\n\x00;") {
			toolError(&configValueError{})
			return original, false
		}
		body = replaceConfig(body, e, v)
	}
	if p.action == 3 {
		return editText(rel, body)
	}
	return body, body != original
}

type configValueError struct{}

func (*configValueError) Error() string {
	return "Invalid configuration value; changes were not saved."
}
