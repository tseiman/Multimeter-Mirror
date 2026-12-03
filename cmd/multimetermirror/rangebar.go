package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
	"github.com/tseiman/Multimeter-Mirror/internal/display"
	"github.com/tseiman/Multimeter-Mirror/internal/i18n"
)

type rangeBar struct {
	widget.BaseWidget
	reading      display.RangeReading
	mobileLayout bool
	portrait     bool
}

func newRangeBar() *rangeBar { b := &rangeBar{}; b.ExtendBaseWidget(b); return b }
func (b *rangeBar) Set(reading display.RangeReading) {
	if b.reading == reading {
		return
	}
	b.reading = reading
	b.Refresh()
}
func (b *rangeBar) CreateRenderer() fyne.WidgetRenderer {
	label := canvas.NewText(i18n.T("Primary range"), color.NRGBA{152, 177, 183, 255})
	label.TextSize = 11
	track := canvas.NewRaster(func(w, h int) image.Image { return drawRange(display.RangeReading{}, w, h) })
	return &rangeRenderer{bar: b, label: label, track: track}
}

type rangeRenderer struct {
	bar   *rangeBar
	label *canvas.Text
	track *canvas.Raster
}

func (r *rangeRenderer) Layout(size fyne.Size) {
	scale := float32(1)
	if r.bar.mobileLayout && size.Width < 600 {
		scale = size.Width / 844
	}
	if r.bar.portrait {
		r.label.TextSize = 10
		r.label.Move(fyne.NewPos(10, (size.Height-r.label.MinSize().Height)/2))
		r.label.Resize(fyne.NewSize(130, r.label.MinSize().Height))
		r.track.Move(fyne.NewPos(148, 4))
		r.track.Resize(fyne.NewSize(max(float32(1), size.Width-158), max(float32(1), size.Height-8)))
		return
	}
	r.label.TextSize = max(float32(6), 11*scale)
	r.label.Move(fyne.NewPos(8*scale, (size.Height-r.label.MinSize().Height)/2))
	r.label.Resize(fyne.NewSize(175*scale, r.label.MinSize().Height))
	r.track.Move(fyne.NewPos(190*scale, 3*scale))
	r.track.Resize(fyne.NewSize(max(1, size.Width-198*scale), size.Height-6*scale))
}
func (r *rangeRenderer) MinSize() fyne.Size {
	if r.bar.mobileLayout {
		return fyne.NewSize(300, 32)
	}
	return fyne.NewSize(440, 32)
}
func (r *rangeRenderer) Refresh() {
	reading := r.bar.reading
	r.label.Text = i18n.T("Range unavailable")
	if reading.Available {
		n, u := display.Engineering(reading.Upper, reading.Unit)
		if strings.Contains(n, ".") {
			n = strings.TrimRight(strings.TrimRight(n, "0"), ".")
		}
		r.label.Text = fmt.Sprintf("0 … %s %s · %.0f%%", n, u, reading.Fraction*100)
	}
	r.track.Generator = func(w, h int) image.Image { return drawRange(reading, w, h) }
	r.track.Refresh()
	r.label.Refresh()
	r.Layout(r.bar.Size())
}
func (r *rangeRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.label, r.track} }
func (r *rangeRenderer) Destroy()                     {}
func drawRange(reading display.RangeReading, width, height int) image.Image {
	out := image.NewRGBA(image.Rect(0, 0, max(1, width), max(1, height)))
	on := color.NRGBA{139, 255, 209, 255}
	if reading.Over {
		on = color.NRGBA{255, 119, 107, 255}
	}
	const segments = 50
	for i := 0; i < segments; i++ {
		x0 := i * width / segments
		x1 := (i+1)*width/segments - 2
		if x1 <= x0 {
			x1 = x0 + 1
		}
		ink := color.NRGBA{30, 56, 60, 255}
		if reading.Available && float64(i) < reading.Fraction*segments {
			ink = on
		}
		draw.Draw(out, image.Rect(x0, height/4, x1, height*3/4), image.NewUniform(ink), image.Point{}, draw.Src)
	}
	for i := 0; i <= 10; i++ {
		x := min(width-1, i*(width-1)/10)
		draw.Draw(out, image.Rect(x, height*3/4, min(width, x+1), height), image.NewUniform(color.NRGBA{106, 133, 141, 255}), image.Point{}, draw.Src)
	}
	return out
}
