package main

func gradientColor(x, width int) uint32 {
	return interpolateGradient(x, width, [3]int{34, 227, 240}, [3]int{150, 112, 255}, [3]int{255, 61, 139})
}
func sunsetColor(x, width int) uint32 {
	return interpolateGradient(x, width, [3]int{255, 240, 122}, [3]int{255, 179, 71}, [3]int{255, 61, 139})
}
func interpolateGradient(x, width int, start, middle, end [3]int) uint32 {
	if width <= 1 {
		return uint32(start[0]) | uint32(start[1])<<8 | uint32(start[2])<<16
	}
	if x < 0 {
		x = 0
	}
	if x >= width {
		x = width - 1
	}
	t := float64(x) * 2 / float64(width-1)
	a, b := start, middle
	if t >= 1 {
		t--
		a, b = b, end
	}
	var c uint32
	for i := 0; i < 3; i++ {
		c |= uint32(float64(a[i])+float64(b[i]-a[i])*t+0.5) << uint(8*i)
	}
	return c
}
