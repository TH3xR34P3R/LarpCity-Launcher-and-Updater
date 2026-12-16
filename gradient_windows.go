package main

import "unsafe"

func drawTaskGradient(dc uintptr, r rect, percent int) {
	call("FillRect", dc, rp(&r), darkBrush)
	w := int(r.Right - r.Left)
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	drawGradientTrack(dc, r, w*percent/100)
}

// drawGradientTrack reveals a fixed full-width gradient up to filled pixels.
func drawGradientTrack(dc uintptr, r rect, filled int) {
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
	n := filled
	if n < 0 {
		n = 0
	}
	if n > w {
		n = w
	}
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

// Paint the existing full-width title with a warm sunset gradient. Each clip
// band uses the same text origin, so glyph spacing and alignment stay intact.
func drawBrandGradient(dc uintptr, r rect) {
	call("FillRect", dc, rp(&r), darkBrush)
	saved := gc("SaveDC", dc)
	if saved == 0 {
		return
	}
	defer gc("RestoreDC", dc, saved)
	gc("SelectObject", dc, brandFont)
	gc("SetBkMode", dc, 1)
	w := int(r.Right - r.Left)
	for x := 0; x < w; x += 3 {
		band := gc("SaveDC", dc)
		if band == 0 {
			break
		}
		right := x + 3
		if right > w {
			right = w
		}
		gc("IntersectClipRect", dc, uintptr(r.Left+int32(x)), uintptr(r.Top), uintptr(r.Left+int32(right)), uintptr(r.Bottom))
		gc("SetTextColor", dc, uintptr(sunsetColor(x, w)))
		call("DrawTextW", dc, ptr("LARPCITY LAUNCHER & UPDATER"), ^uintptr(0), rp(&r), 0x824)
		gc("RestoreDC", dc, band)
	}
}
