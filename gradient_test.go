package main

import "testing"

func TestGradient(t *testing.T) {
	for _, v := range []struct {
		x int
		c uint32
	}{{0, 0xf0e322}, {50, 0xff7096}, {100, 0x8b3dff}} {
		if got := gradientColor(v.x, 101); got != v.c {
			t.Fatalf("%d: %x", v.x, got)
		}
	}
}

func TestSunset(t *testing.T) {
	for _, v := range []struct {
		x int
		c uint32
	}{{0, 0x7af0ff}, {50, 0x47b3ff}, {100, 0x8b3dff}} {
		if got := sunsetColor(v.x, 101); got != v.c {
			t.Fatalf("%d: %x", v.x, got)
		}
	}
}
