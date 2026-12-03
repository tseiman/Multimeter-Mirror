package main

import (
	"image"
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
	"github.com/tseiman/Multimeter-Mirror/internal/display"
)

// Plain mode uses Fyne's text renderer and skips the dot-matrix image generator.
type measurementText struct {
	widget.BaseWidget
	value string
	ink   color.NRGBA
	plain bool
}

func newMeasurementText(value string, ink color.NRGBA) *measurementText {
	text := &measurementText{value: value, ink: ink}
	text.ExtendBaseWidget(text)
	return text
}
func (t *measurementText) Set(value string, ink color.NRGBA, plain bool) {
	if t.value == value && t.ink == ink && t.plain == plain {
		return
	}
	t.value = value
	t.ink = ink
	t.plain = plain
	t.Refresh()
}
func (t *measurementText) CreateRenderer() fyne.WidgetRenderer {
	matrix := canvas.NewRaster(func(w, h int) image.Image { return display.DrawVFD(t.value, t.ink, w, h) })
	matrix.ScaleMode = canvas.ImageScalePixels
	text := canvas.NewText(t.value, t.ink)
	text.TextStyle.Monospace = true
	text.Alignment = fyne.TextAlignCenter
	if t.plain {
		matrix.Hide()
	} else {
		text.Hide()
	}
	return &measurementTextRenderer{value: t, matrix: matrix, text: text}
}

type measurementTextRenderer struct {
	value  *measurementText
	matrix *canvas.Raster
	text   *canvas.Text
}

func (r *measurementTextRenderer) MinSize() fyne.Size { return fyne.NewSize(1, 1) }
func (r *measurementTextRenderer) Layout(size fyne.Size) {
	if !r.value.plain {
		r.matrix.Resize(size)
		return
	}
	style := fyne.TextStyle{Monospace: true}
	measured := fyne.MeasureText(r.text.Text, 100, style)
	reference := fyne.MeasureText("0123456789", 100, style)
	fit := math.Min(float64(max(float32(1), size.Width-4)/max(float32(1), measured.Width)), float64(max(float32(1), size.Height-4)/max(float32(1), reference.Height)))
	fontSize := float32(100 * fit)
	if r.text.TextSize != fontSize {
		r.text.TextSize = fontSize
		r.text.Refresh()
	}
	height := r.text.MinSize().Height
	r.text.Move(fyne.NewPos(0, (size.Height-height)/2))
	r.text.Resize(fyne.NewSize(size.Width, height))
}
func (r *measurementTextRenderer) Refresh() {
	text, ink := r.value.value, r.value.ink
	if r.value.plain {
		// Reserve a sign column so a changing sign does not shift the digits.
		if len(text) > 0 && (text[0] >= '0' && text[0] <= '9' || text[0] == '.') {
			text = " " + text
		}
		r.text.Text = text
		r.text.Color = ink
		r.text.Show()
		r.matrix.Hide()
		r.text.Refresh()
	} else {
		r.matrix.Generator = func(w, h int) image.Image { return display.DrawVFD(text, ink, w, h) }
		r.text.Hide()
		r.matrix.Show()
		r.matrix.Refresh()
	}
	r.Layout(r.value.Size())
}
func (r *measurementTextRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.matrix, r.text}
}
func (r *measurementTextRenderer) Destroy() {}
