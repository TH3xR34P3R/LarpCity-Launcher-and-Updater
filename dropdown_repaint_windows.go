package main

// Clear popup state in the caller before destroying rows: painting may reenter.
func destroyDropdownRows(rows []uintptr) {
	for _, h := range rows {
		if h != 0 {
			call("ShowWindow", h, 0)
			call("DestroyWindow", h)
		}
	}
}

// Invalidate and erase the exposed parent and repaint surviving child controls.
func repaintDropdownSurface(h uintptr) {
	if h != 0 {
		call("RedrawWindow", h, 0, 0, 0x0001|0x0004|0x0080|0x0100)
	}
}
