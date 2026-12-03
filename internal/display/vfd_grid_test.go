package display

import (
	"image/color"
	"testing"
)

func TestVFDGridHasUniformSquareDotsAndGaps(t *testing.T) {
	for _, size := range [][2]int{{600, 90}, {1199, 179}, {237, 27}, {41, 19}} {
		img := DrawVFD("12.345", color.NRGBA{139, 255, 209, 255}, size[0], size[1])
		for y := 0; y < size[1]; y++ {
			for x := 0; x < size[0]; x++ {
				pixel := img.RGBAAt(x, y)
				if x%3 == 2 || y%3 == 2 {
					if pixel.A != 0 {
						t.Fatalf("grid gap filled at %d,%d for %v", x, y, size)
					}
				} else {
					origin := img.RGBAAt(x-x%3, y-y%3)
					if pixel != origin {
						t.Fatalf("dot is not a uniform 2×2 square at %d,%d for %v", x, y, size)
					}
				}
			}
		}
	}
}
