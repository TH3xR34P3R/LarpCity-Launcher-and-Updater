package main

import "testing"

func TestGradient(t *testing.T) {
	for _, v := range []struct {
		x int
		c uint32
	}{{0, 0xe7d926}, {50, 0xff7084}, {100, 0x8c39ff}} {
		if got := gradientColor(v.x, 101); got != v.c {
			t.Fatalf("%d: %x", v.x, got)
		}
	}
}
