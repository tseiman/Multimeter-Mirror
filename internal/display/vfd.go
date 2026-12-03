package display

import (
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"image"
	"image/color"
	"math"
	"strings"
	"sync"
)

// Original small matrix glyphs, drawn as colored phosphor dots. No external
// font, OCR model, browser, or platform-specific rendering is required.
var fallbackGlyphs = map[rune][]string{
	'0': {"01110", "10001", "10011", "10101", "11001", "10001", "01110"},
	'1': {"00100", "01100", "00100", "00100", "00100", "00100", "01110"},
	'2': {"01110", "10001", "00001", "00010", "00100", "01000", "11111"},
	'3': {"11110", "00001", "00001", "01110", "00001", "00001", "11110"},
	'4': {"00010", "00110", "01010", "10010", "11111", "00010", "00010"},
	'5': {"11111", "10000", "10000", "11110", "00001", "00001", "11110"},
	'6': {"00110", "01000", "10000", "11110", "10001", "10001", "01110"},
	'7': {"11111", "00001", "00010", "00100", "01000", "01000", "01000"},
	'8': {"01110", "10001", "10001", "01110", "10001", "10001", "01110"},
	'9': {"01110", "10001", "10001", "01111", "00001", "00010", "01100"},
	'.': {"00", "00", "00", "00", "00", "11", "11"},
	'-': {"000", "000", "000", "111", "000", "000", "000"},
	'+': {"000", "010", "010", "111", "010", "010", "000"},
	'E': {"11111", "10000", "10000", "11110", "10000", "10000", "11111"},
	'O': {"01110", "10001", "10001", "10001", "10001", "10001", "01110"},
	'P': {"11110", "10001", "10001", "11110", "10000", "10000", "10000"},
	'N': {"10001", "11001", "11001", "10101", "10011", "10011", "10001"},
	'V': {"10001", "10001", "10001", "10001", "10001", "01010", "00100"},
	'R': {"11110", "10001", "10001", "11110", "10100", "10010", "10001"},
	'?': {"01110", "10001", "00001", "00010", "00100", "00000", "00100"},
	' ': {"000", "000", "000", "000", "000", "000", "000"},
}

var denseOnce sync.Once
var denseGlyphs map[rune][]string

func matrixGlyphs() map[rune][]string {
	denseOnce.Do(func() {
		denseGlyphs = fallbackGlyphs
		parsed, err := opentype.Parse(goregular.TTF)
		if err != nil {
			return
		}
		face, err := opentype.NewFace(parsed, &opentype.FaceOptions{Size: 40, DPI: 72, Hinting: font.HintingNone})
		if err != nil {
			return
		}
		defer face.Close()
		result := map[rune][]string{}
		for r := range fallbackGlyphs {
			alpha := image.NewAlpha(image.Rect(0, 0, 28, 44))
			drawer := font.Drawer{Dst: alpha, Src: image.White, Face: face, Dot: fixed.P(1, 35)}
			drawer.DrawString(string(r))
			rows := make([]string, 27)
			for gy := 0; gy < 27; gy++ {
				row := make([]byte, 18)
				for gx := 0; gx < 18; gx++ {
					x0 := int(float64(gx) * 1.45)
					x1 := min(28, int(math.Ceil(float64(gx+1)*1.45)))
					y0 := int(float64(gy) * 1.45)
					y1 := min(44, int(math.Ceil(float64(gy+1)*1.45)))
					total, count := 0, 0
					for y := y0; y < y1; y++ {
						for x := x0; x < x1; x++ {
							total += int(alpha.AlphaAt(x, y).A)
							count++
						}
					}
					row[gx] = '0'
					if count > 0 && total/count > 72 {
						row[gx] = '1'
					}
				}
				rows[gy] = string(row)
			}
			if r == '.' || r == '-' || r == '+' || r == ' ' {
				left, right := 18, -1
				for _, line := range rows {
					for x, b := range line {
						if b == '1' {
							left = min(left, x)
							right = max(right, x)
						}
					}
				}
				if right >= left {
					for y := range rows {
						rows[y] = rows[y][max(0, left-1):min(18, right+2)]
					}
				} else {
					for y := range rows {
						rows[y] = "000000"
					}
				}
			}
			result[r] = rows
		}
		// All characters share the same baseline; retain a small common margin.
		for r, rows := range result {
			result[r] = rows[3:25]
		}
		denseGlyphs = result
	})
	return denseGlyphs
}

func drawLegacyVFD(text string, ink color.NRGBA, width, height int) *image.RGBA {
	width = max(1, width)
	height = max(1, height)
	out := image.NewRGBA(image.Rect(0, 0, width, height))
	glyphs := matrixGlyphs()
	chars := []rune(strings.ToUpper(text))
	columns := 0
	for _, r := range chars {
		g, ok := glyphs[r]
		if !ok {
			g = glyphs['?']
		}
		columns += len(g[0]) + 1
	}
	columns = max(1, columns-1)
	rowCount := len(glyphs['0'])
	pitch := math.Min(float64(width)/float64(columns+1), float64(height)/float64(rowCount+1))
	left := (float64(width) - float64(columns)*pitch) / 2
	top := (float64(height) - float64(rowCount)*pitch) / 2
	column := 0
	for _, r := range chars {
		g, ok := glyphs[r]
		if !ok {
			g = glyphs['?']
		}
		for y, line := range g {
			for x, bit := range line {
				cx := left + (float64(column+x)+0.5)*pitch
				cy := top + (float64(y)+0.5)*pitch
				intensity := 0.025
				if bit == '1' {
					intensity = 1
				}
				radius := pitch * 0.5
				for py := max(0, int(cy-radius)); py < min(height, int(cy+radius)+1); py++ {
					for px := max(0, int(cx-radius)); px < min(width, int(cx+radius)+1); px++ {
						distance := math.Max(math.Abs(float64(px)+0.5-cx), math.Abs(float64(py)+0.5-cy)) / pitch
						strength := 0.0
						if distance < 0.45 {
							strength = intensity
						} else if bit == '1' && distance < 0.5 {
							strength = 0.10 * (0.5 - distance) / 0.05
						}
						if strength == 0 {
							continue
						}
						c := color.NRGBA{uint8(float64(ink.R) * strength), uint8(float64(ink.G) * strength), uint8(float64(ink.B) * strength), uint8(255 * strength)}
						old := out.RGBAAt(px, py)
						out.SetRGBA(px, py, color.RGBA{max(old.R, c.R), max(old.G, c.G), max(old.B, c.B), max(old.A, c.A)})
					}
				}
			}
		}
		column += len(g[0]) + 1
	}
	return out
}

// VFDPitch is a display-wide physical-pixel pitch, independent of text size.
// Font sizes change the number of illuminated cells, never the cell size.
const VFDPitch = 2.25

var outlineOnce sync.Once
var outlineFont *opentype.Font

func DrawVFD(text string, ink color.NRGBA, width, height int) *image.RGBA {
	width = max(1, width)
	height = max(1, height)
	outlineOnce.Do(func() { outlineFont, _ = opentype.Parse(goregular.TTF) })
	if outlineFont == nil {
		return drawLegacyVFD(text, ink, width, height)
	}
	size := float64(height) * 1.5
	face, _ := opentype.NewFace(outlineFont, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingNone})
	bounds, _ := font.BoundString(face, text)
	bw, bh := float64(bounds.Max.X-bounds.Min.X)/64, float64(bounds.Max.Y-bounds.Min.Y)/64
	scale := math.Min(float64(max(1, width-4))/math.Max(1, bw), float64(max(1, height-4))/math.Max(1, bh))
	_ = face.Close()
	face, _ = opentype.NewFace(outlineFont, &opentype.FaceOptions{Size: math.Max(1, size*scale), DPI: 72, Hinting: font.HintingNone})
	defer face.Close()
	bounds, _ = font.BoundString(face, text)
	bw, bh = float64(bounds.Max.X-bounds.Min.X)/64, float64(bounds.Max.Y-bounds.Min.Y)/64
	mask := image.NewAlpha(image.Rect(0, 0, width, height))
	drawer := font.Drawer{Dst: mask, Src: image.White, Face: face, Dot: fixed.Point26_6{
		X: fixed.Int26_6(((float64(width)-bw)/2 - float64(bounds.Min.X)/64) * 64),
		Y: fixed.Int26_6(((float64(height)-bh)/2 - float64(bounds.Min.Y)/64) * 64),
	}}
	if text == "-" || text == "—" || text == "–" {
		// Missing values use a short horizontal stroke, never a stretched glyph.
		half := max(8, min(width/6, height/3))
		for y := max(0, height/2-1); y < min(height, height/2+2); y++ {
			for x := max(0, width/2-half); x < min(width, width/2+half); x++ {
				mask.SetAlpha(x, y, color.Alpha{A: 255})
			}
		}
	} else {
		drawer.DrawString(text)
	}
	cols, rows := int(math.Ceil(float64(width)/VFDPitch)), int(math.Ceil(float64(height)/VFDPitch))
	cells := make([]float64, cols*rows)
	for cy := 0; cy < rows; cy++ {
		for cx := 0; cx < cols; cx++ {
			x, y := (float64(cx)+.5)*VFDPitch, (float64(cy)+.5)*VFDPitch
			total := 0.0
			for _, offset := range [][2]float64{{0, 0}, {-.5, 0}, {.5, 0}, {0, -.5}, {0, .5}} {
				total += float64(mask.AlphaAt(int(x+offset[0]), int(y+offset[1])).A) / 255
			}
			cells[cy*cols+cx] = total / 5
		}
	}
	out := image.NewRGBA(mask.Rect)
	for y := 0; y < height; y++ {
		cy := int(float64(y) / VFDPitch)
		dy := math.Abs(float64(y)+.5-(float64(cy)+.5)*VFDPitch) / VFDPitch
		for x := 0; x < width; x++ {
			cx := int(float64(x) / VFDPitch)
			dx := math.Abs(float64(x)+.5-(float64(cx)+.5)*VFDPitch) / VFDPitch
			d := math.Max(dx, dy)
			core := math.Min(1, math.Max(0, (.46-d)/.10))
			halo := math.Max(0, (.55-d)/.20) * .035
			light := cells[cy*cols+cx]
			intensity := math.Min(1, (.018+light*.982)*core+light*halo)
			a := float64(ink.A) * intensity
			out.SetRGBA(x, y, color.RGBA{uint8(float64(ink.R) * a / 255), uint8(float64(ink.G) * a / 255), uint8(float64(ink.B) * a / 255), uint8(a)})
		}
	}
	return out
}
