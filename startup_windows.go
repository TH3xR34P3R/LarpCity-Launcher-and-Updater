package main

import (
	"syscall"
	"unsafe"
)

type startupRect struct{ Left, Top, Right, Bottom int32 }
type startupMonitorInfo struct {
	Size          uint32
	Monitor, Work startupRect
	Flags         uint32
}

// Center on the monitor containing the mouse at launch, within its work area.
func startupPosition(width, height int32) (uintptr, uintptr) {
	u := syscall.NewLazyDLL("user32.dll")
	var p struct{ X, Y int32 }
	ok, _, _ := u.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&p)))
	var monitor uintptr
	if ok != 0 {
		monitor, _, _ = u.NewProc("MonitorFromPoint").Call(uintptr(uint64(uint32(p.X))|uint64(uint32(p.Y))<<32), 2)
	}
	var info startupMonitorInfo
	info.Size = uint32(unsafe.Sizeof(info))
	var result uintptr
	if monitor != 0 {
		result, _, _ = u.NewProc("GetMonitorInfoW").Call(monitor, uintptr(unsafe.Pointer(&info)))
	}
	if result == 0 {
		result, _, _ = u.NewProc("SystemParametersInfoW").Call(0x30, 0, uintptr(unsafe.Pointer(&info.Work)), 0)
	}
	if result == 0 {
		return 40, 40
	}
	x, y := centeredPosition(info.Work, width, height)
	return uintptr(x), uintptr(y)
}
func centeredPosition(r startupRect, w, h int32) (int32, int32) {
	x, y := r.Left, r.Top
	if r.Right-r.Left > w {
		x += (r.Right - r.Left - w) / 2
	}
	if r.Bottom-r.Top > h {
		y += (r.Bottom - r.Top - h) / 2
	}
	return x, y
}
