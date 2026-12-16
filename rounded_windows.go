package main

import "syscall"
import "unsafe"

func roundedFill(dc uintptr, r rect, brush uintptr) {
	call("FillRect", dc, rp(&r), darkBrush)
	old := gc("SelectObject", dc, brush)
	outline := gc("GetStockObject", 8)
	if brush == buttonBrush {
		if p := gc("CreatePen", 0, 1, themeSelected); p != 0 {
			outline = p
			defer gc("DeleteObject", p)
		}
	}
	pen := gc("SelectObject", dc, outline)
	gc("RoundRect", dc, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right), uintptr(r.Bottom), 12, 12)
	gc("SelectObject", dc, pen)
	gc("SelectObject", dc, old)
}
func roundedColor(dc uintptr, r rect, c uintptr) {
	b := gc("CreateSolidBrush", c)
	roundedFill(dc, r, b)
	gc("DeleteObject", b)
}
func roundControl(h uintptr) {
	var r rect
	call("GetClientRect", h, rp(&r))
	if r.Right < 12 || r.Bottom < 12 {
		return
	}
	region := gc("CreateRoundRectRgn", 0, 0, uintptr(r.Right), uintptr(r.Bottom), 14, 14)
	if region != 0 && call("SetWindowRgn", h, region, 1) == 0 {
		gc("DeleteObject", region)
	}
}
func darkWindow(h uintptr) {
	d := syscall.NewLazyDLL("dwmapi.dll")
	f := d.NewProc("DwmSetWindowAttribute")
	if f.Find() != nil {
		return
	}
	v := uint32(1)
	f.Call(h, 20, uintptr(unsafe.Pointer(&v)), 4)
	v = 2
	f.Call(h, 33, uintptr(unsafe.Pointer(&v)), 4)
}
func descriptionHeight(h uintptr, text string, width int) int {
	if text == "" {
		return 0
	}
	dc := call("GetDC", h)
	if dc == 0 {
		return 60
	}
	old := gc("SelectObject", dc, uiFont)
	r := rect{0, 0, int32(width), 0}
	call("DrawTextW", dc, ptr(text), ^uintptr(0), rp(&r), 0x450)
	gc("SelectObject", dc, old)
	call("ReleaseDC", h, dc)
	return int(r.Bottom) + 6
}

// A solid inset rounded focus ring preserves keyboard navigation visibility.
func themedFocus(dc uintptr, r rect, color uintptr) {
	if r.Right-r.Left < 10 || r.Bottom-r.Top < 10 {
		return
	}
	pen := gc("CreatePen", 0, 1, color)
	if pen == 0 {
		return
	}
	op := gc("SelectObject", dc, pen)
	ob := gc("SelectObject", dc, gc("GetStockObject", 5))
	gc("RoundRect", dc, uintptr(r.Left+2), uintptr(r.Top+2), uintptr(r.Right-2), uintptr(r.Bottom-2), 8, 8)
	gc("SelectObject", dc, ob)
	gc("SelectObject", dc, op)
	gc("DeleteObject", pen)
}
