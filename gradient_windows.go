package main

import "unsafe"

func drawTaskGradient(dc uintptr, r rect, percent int) {
	call("FillRect", dc, rp(&r), darkBrush)
	w := int(r.Right - r.Left)
	h := r.Bottom - r.Top
	if w <= 0 || h <= 0 {
		return
	}
	region := gc("CreateRoundRectRgn", uintptr(r.Left), uintptr(r.Top), uintptr(r.Right+1), uintptr(r.Bottom+1), 6, 6)
	saved := gc("SaveDC", dc)
	if region != 0 && saved != 0 {
		gc("ExtSelectClipRgn", dc, region, 1)
	}
	call("FillRect", dc, rp(&r), buttonBrush)
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	n := w * percent / 100
	// DC_BRUSH avoids allocating a GDI brush for every column.
	brush := gc("GetStockObject", 18)
	for x := 0; x < n; x++ {
		gc("SetDCBrushColor", dc, uintptr(gradientColor(x, w)))
		col := rect{r.Left + int32(x), r.Top, r.Left + int32(x) + 1, r.Bottom}
		call("FillRect", dc, uintptr(unsafe.Pointer(&col)), brush)
	}
	if saved != 0 {
		gc("RestoreDC", dc, saved)
	}
	if region != 0 {
		gc("DeleteObject", region)
	}
}
