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

func TestChangingDigitsDoesNotMoveUnchangedColumns(t *testing.T) {
	ink := color.NRGBA{139, 255, 209, 255}
	for _, size := range [][2]int{{720, 90}, {1200, 180}, {240, 30}} {
		for _, pair := range [][2]string{{"1.11111", "1.11114"}, {"0.000831111", "0.000831119"}, {"111111", "111110"}} {
			a := DrawVFD(pair[0], ink, size[0], size[1])
			b := DrawVFD(pair[1], ink, size[0], size[1])
			lit := false
			for y := 0; y < size[1]; y++ {
				for x := 0; x < size[0]*3/5; x++ {
					if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
						t.Fatalf("unchanged digit moved for %v at %d,%d, size %v", pair, x, y, size)
					}
					if a.RGBAAt(x, y).A > 100 {
						lit = true
					}
				}
			}
			if !lit {
				t.Fatal("comparison region contains no digits")
			}
		}
	}
}

func TestSignDoesNotMoveDigits(t *testing.T) {
	ink := color.NRGBA{139, 255, 209, 255}
	a := DrawVFD("1.23456", ink, 720, 90)
	b := DrawVFD("-1.23456", ink, 720, 90)
	// The reserved sign is left of the central number; every digit remains fixed.
	for y := 0; y < 90; y++ {
		for x := 720 / 3; x < 720; x++ {
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				t.Fatalf("sign moved digits at %d,%d", x, y)
			}
		}
	}
}
