package main

import (
	"math"
	"strconv"
	"syscall"
	"unsafe"
)

var sensitivityCallback = syscall.NewCallback(sensitivityProc)

func registerSensitivity(inst uintptr) {
	c := wc{Proc: sensitivityCallback, Instance: inst, Background: darkBrush, Name: ptr("LarpcitySensitivity2615"), Cursor: call("LoadCursorW", 0, 32649)}
	call("RegisterClassW", uintptr(unsafe.Pointer(&c)))
}
func sensitivityProc(h, m, w, l uintptr) uintptr {
	if cp == nil {
		return call("DefWindowProcW", h, m, w, l)
	}
	ed := cp.sliders[h]
	var r rect
	call("GetClientRect", h, rp(&r))
	left, right := 10, int(r.Right)-10
	if right <= left {
		right = left + 1
	}
	n, err := strconv.ParseFloat(windowText(ed), 64)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
		n = 1
	}
	n = math.Max(.05, math.Min(10, n))
	set := func(v float64) {
		if ed != 0 {
			v = math.Max(.05, math.Min(10, v))
			call("SetWindowTextW", ed, ptr(strconv.FormatFloat(v, 'f', 2, 64)))
			call("InvalidateRect", h, 0, 0)
		}
	}
	switch m {
	case 0x14:
		return 1
	case 0xf:
		var ps [80]byte
		dc := call("BeginPaint", h, uintptr(unsafe.Pointer(&ps[0])))
		cy := r.Bottom / 2
		x := int32(left + int(math.Round((n-.05)/9.95*float64(right-left))))
		// Paint the entire control in one buffered frame when possible.
		mem := gc("CreateCompatibleDC", dc)
		bmp := uintptr(0)
		old := uintptr(0)
		target := dc
		if mem != 0 {
			bmp = gc("CreateCompatibleBitmap", dc, uintptr(r.Right), uintptr(r.Bottom))
			if bmp != 0 {
				old = gc("SelectObject", mem, bmp)
				target = mem
			}
		}
		call("FillRect", target, rp(&r), darkBrush)
		drawGradientTrack(target, rect{int32(left), cy - 3, int32(right), cy + 3}, int(x)-left)
		color := uintptr(gradientColor(int(x)-left, right-left))
		if call("GetCapture") == h {
			color = themePink
		}
		b := gc("CreateSolidBrush", color)
		ob := gc("SelectObject", target, b)
		op := gc("SelectObject", target, gc("GetStockObject", 8))
		gc("Ellipse", target, uintptr(x-7), uintptr(cy-7), uintptr(x+7), uintptr(cy+7))
		gc("SelectObject", target, op)
		gc("SelectObject", target, ob)
		gc("DeleteObject", b)
		if call("GetFocus") == h {
			themedFocus(target, r, themeCyan)
		}
		if target == mem {
			gc("BitBlt", dc, 0, 0, uintptr(r.Right), uintptr(r.Bottom), mem, 0, 0, 0xcc0020)
			gc("SelectObject", mem, old)
			gc("DeleteObject", bmp)
		}
		if mem != 0 {
			gc("DeleteDC", mem)
		}
		call("EndPaint", h, uintptr(unsafe.Pointer(&ps[0])))
		return 0
	case 0x201:
		call("SetFocus", h)
		call("SetCapture", h)
		fallthrough
	case 0x200:
		if call("GetCapture") == h {
			x := int(int16(l))
			set(.05 + 9.95*float64(x-left)/float64(right-left))
		}
		return 0
	case 0x202:
		if call("GetCapture") == h {
			call("ReleaseCapture")
		}
		call("InvalidateRect", h, 0, 0)
		return 0
	case 0x215, 7, 8:
		call("InvalidateRect", h, 0, 0)
		return 0
	case 0x87:
		return 1
	case 0x100:
		switch w {
		case 37, 40:
			set(n - .01)
		case 38, 39:
			set(n + .01)
		case 33:
			set(n + .1)
		case 34:
			set(n - .1)
		case 36:
			set(.05)
		case 35:
			set(10)
		default:
			return call("DefWindowProcW", h, m, w, l)
		}
		return 0
	}
	return call("DefWindowProcW", h, m, w, l)
}
