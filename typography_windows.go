package main

import (
	"embed"
	"runtime"
	"unsafe"
)

//go:embed fonts/*.ttf fonts/*-OFL.txt
var typographyAssets embed.FS

var brandFont, subtitleFont uintptr

// Register embedded fonts privately for this process only.
func loadTypography() func() {
	var loaded []uintptr
	for _, name := range []string{"Barlow-Regular.ttf", "Barlow-Medium.ttf", "Barlow-SemiBold.ttf", "Barlow-Bold.ttf", "Barlow-Black.ttf"} {
		data, err := typographyAssets.ReadFile("fonts/" + name)
		if err != nil || len(data) == 0 {
			continue
		}
		var count uint32
		handle := gc("AddFontMemResourceEx", uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)), 0, uintptr(unsafe.Pointer(&count)))
		runtime.KeepAlive(data)
		if handle != 0 {
			loaded = append(loaded, handle)
		}
	}
	uiFont = typographyFont("Barlow", 16, 400)
	headingFont = typographyFont("Barlow", 24, 700)
	buttonFont = typographyFont("Barlow SemiBold", 16, 400)
	brandFont = typographyFont("Barlow Black", 42, 400)
	subtitleFont = typographyFont("Barlow Medium", 24, 400)
	launchFont = typographyFont("Barlow SemiBold", 16, 400)
	sectionFont = typographyFont("Barlow SemiBold", 15, 400)
	return func() {
		for _, f := range []uintptr{uiFont, headingFont, sectionFont, buttonFont, launchFont, brandFont, subtitleFont} {
			if f != 0 {
				gc("DeleteObject", f)
			}
		}
		for _, handle := range loaded {
			gc("RemoveFontMemResourceEx", handle)
		}
	}
}

// GDI may silently substitute a font; check the actual selected face.
func typographyFont(face string, size, weight uintptr) uintptr {
	makeFont := func(name string, h, w uintptr) uintptr {
		return gc("CreateFontW", ^(h - 1), 0, 0, 0, w, 0, 0, 0, 1, 0, 0, 5, 0, ptr(name))
	}
	f := makeFont(face, size, weight)
	dc := call("GetDC", 0)
	if f != 0 && dc != 0 {
		old := gc("SelectObject", dc, f)
		var actual [64]uint16
		n := gc("GetTextFaceW", dc, uintptr(len(actual)), uintptr(unsafe.Pointer(&actual[0])))
		gc("SelectObject", dc, old)
		call("ReleaseDC", 0, dc)
		if n != 0 && utf16Face(actual[:]) == face {
			return f
		}
	} else if dc != 0 {
		call("ReleaseDC", 0, dc)
	}
	if f != 0 {
		gc("DeleteObject", f)
	}
	switch face {
	case "Barlow Black":
		weight = 900
	case "Barlow SemiBold":
		weight = 600
	case "Barlow Medium":
		weight = 500
	}
	return makeFont("Segoe UI", size, weight)
}
func utf16Face(s []uint16) string {
	var r []rune
	for _, c := range s {
		if c == 0 {
			break
		}
		r = append(r, rune(c))
	}
	return string(r)
}
