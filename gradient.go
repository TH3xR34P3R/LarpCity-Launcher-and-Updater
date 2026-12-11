package main

const larpcityReleaseNotes = "https://git.larpcity.xyz/larpcity/larp/releases"
const larpcityReleaseAPI = "https://git.larpcity.xyz/api/v1/repos/larpcity/larp/releases?limit=30"

func gradientColor(x, width int) uint32 {
	if width <= 1 {
		return 0xe7d926
	}
	if x < 0 {
		x = 0
	}
	if x >= width {
		x = width - 1
	}
	t := float64(x) * 2 / float64(width-1)
	a, b := [3]int{38, 217, 231}, [3]int{132, 112, 255}
	if t >= 1 {
		t--
		a, b = b, [3]int{255, 57, 140}
	}
	var c uint32
	for i := 0; i < 3; i++ {
		c |= uint32(float64(a[i])+float64(b[i]-a[i])*t+0.5) << uint(8*i)
	}
	return c
}
