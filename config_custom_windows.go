package main

import (
	"syscall"
	"unsafe"
)

func (p *configPanel) closePopup() {
	rows := p.popup
	p.popup = nil
	if len(rows) == 0 {
		return
	}
	destroyDropdownRows(rows)
	repaintDropdownSurface(p.h)
}
func (p *configPanel) openPopup(i int, anchor uintptr, page int) {
	p.closePopup()
	p.popupIndex = i
	p.popupPage = page
	var r, client rect
	call("GetWindowRect", anchor, rp(&r))
	call("MapWindowPoints", 0, p.h, rp(&r), 2)
	call("GetClientRect", p.h, rp(&client))
	choices := popupChoices(p.entries[i])
	count := len(choices) - page
	if count > 7 {
		count = 7
	}
	n := count
	if page > 0 {
		n++
	}
	if page+count < len(choices) {
		n++
	}
	height := n * 30
	y := int(r.Bottom) + 2
	if y+height > int(client.Bottom)-76 {
		y = int(r.Top) - height - 2
	}
	if y < 145 {
		y = 145
	}
	add := func(label string, id int) {
		h := p.child("BUTTON", label, 0x5001000b, uintptr(r.Left), uintptr(y), uintptr(r.Right-r.Left), 30, uintptr(id))
		roundControl(h)
		call("SetWindowPos", h, 0, 0, 0, 0, 0, 0x13)
		p.popup = append(p.popup, h)
		y += 30
	}
	if page > 0 {
		add("↑ Previous choices", 3900)
	}
	for j := 0; j < count; j++ {
		add(choiceLabel(p.entries[i], choices[page+j]), 3000+j)
	}
	if page+count < len(choices) {
		add("↓ More choices", 3901)
	}
	if len(p.popup) > 0 {
		call("SetFocus", p.popup[0])
		repaintDropdownSurface(p.h)
	}
}
func (p *configPanel) choosePopup(id uintptr) {
	i := p.popupIndex
	anchor := uintptr(0)
	for k, v := range p.comboIDs {
		if v == i {
			anchor = call("GetDlgItem", p.h, k)
			break
		}
	}
	if anchor == 0 {
		p.closePopup()
		return
	}
	if id == 3900 {
		page := p.popupPage - 7
		if page < 0 {
			page = 0
		}
		p.openPopup(i, anchor, page)
		return
	}
	if id == 3901 {
		p.openPopup(i, anchor, p.popupPage+7)
		return
	}
	n := p.popupPage + int(id) - 3000
	if n >= 0 && n < len(popupChoices(p.entries[i])) {
		v := popupChoices(p.entries[i])[n]
		if v == "Custom..." {
			p.closePopup()
			p.collect()
			p.fields = nil
			p.customEdit = i + 1
			p.layout(false)
			return
		}
		p.values[i] = v
		call("SetWindowTextW", anchor, ptr(choiceLabel(p.entries[i], p.values[i])))
	}
	p.closePopup()
	call("SetFocus", anchor)
	call("InvalidateRect", anchor, 0, 0)
}

var configScrollCallback = syscall.NewCallback(configScrollProc)

func registerConfigScroll(inst uintptr) {
	c := wc{Proc: configScrollCallback, Instance: inst, Background: darkBrush, Name: ptr("LarpcityScroll2611"), Cursor: call("LoadCursorW", 0, 32512)}
	call("RegisterClassW", uintptr(unsafe.Pointer(&c)))
}
func configScrollProc(h, m, w, l uintptr) uintptr {
	p := cp
	if p == nil {
		return call("DefWindowProcW", h, m, w, l)
	}
	var r rect
	call("GetClientRect", h, rp(&r))
	height := int(r.Bottom)
	thumb := height
	if len(p.visible) > 0 {
		thumb = height * len(p.fields) / len(p.visible)
	}
	if thumb < 24 {
		thumb = 24
	}
	if thumb > height {
		thumb = height
	}
	travel := height - thumb
	top := 0
	if p.maxOffset > 0 {
		top = travel * p.offset / p.maxOffset
	}
	switch m {
	case 0x14:
		return 1
	case 0xf:
		var ps [80]byte
		dc := call("BeginPaint", h, uintptr(unsafe.Pointer(&ps[0])))
		roundedColor(dc, r, themeBackground)
		if height > 0 {
			color := uintptr(themeCyan)
			if p.dragging {
				color = themePink
			}
			roundedColor(dc, rect{2, int32(top), r.Right - 2, int32(top + thumb)}, color)
		}
		call("EndPaint", h, uintptr(unsafe.Pointer(&ps[0])))
		return 0
	case 0x201:
		p.dragging = true
		call("SetCapture", h)
		fallthrough
	case 0x200:
		if p.dragging && travel > 0 {
			y := int(int16(l>>16)) - thumb/2
			n := y * p.maxOffset / travel
			if n < 0 {
				n = 0
			}
			if n > p.maxOffset {
				n = p.maxOffset
			}
			if n != p.offset {
				p.collect()
				p.fields = nil
				p.offset = n
				p.layout(false)
			}
		}
		return 0
	case 0x202:
		p.dragging = false
		call("ReleaseCapture")
		call("InvalidateRect", h, 0, 0)
		return 0
	case 0x215:
		p.dragging = false
		return 0
	}
	return call("DefWindowProcW", h, m, w, l)
}

func popupChoices(e configEntry) []string {
	if e.custom {
		return append(append([]string{}, e.choices...), "Custom...")
	}
	return e.choices
}
