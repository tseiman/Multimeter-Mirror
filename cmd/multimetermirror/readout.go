package main

import (
	"image"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
	"github.com/tseiman/Multimeter-Mirror/internal/display"
)

var inks = []color.NRGBA{{139, 255, 209, 255}, {255, 210, 119, 255}, {121, 205, 255, 255}}

type readout struct {
	widget.BaseWidget
	field        display.Field
	openUnit     func()
	mobileLayout bool
	portrait     bool
}

func newReadout(role display.Role, open func()) *readout {
	r := &readout{field: display.Field{Role: role, Label: "—", Number: "—"}, openUnit: open}
	r.ExtendBaseWidget(r)
	return r
}
func (r *readout) Set(field display.Field) {
	if field == r.field {
		return
	}
	r.field = field
	r.Refresh()
}
func (r *readout) Tapped(event *fyne.PointEvent) {
	if (r.field.Role == display.Secondary || (r.field.Role == display.Power && r.field.Local)) && r.openUnit != nil {
		r.openUnit()
	}
}
func (r *readout) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(color.NRGBA{10, 23, 27, 255})
	bg.CornerRadius = 12
	label := canvas.NewText("", color.NRGBA{154, 176, 184, 255})
	label.TextSize = 13
	matrix := canvas.NewRaster(func(w, h int) image.Image { return display.DrawVFD("0", inks[0], w, h) })
	matrix.ScaleMode = canvas.ImageScalePixels
	unit := newUnitChip(r.openUnit)
	hint := canvas.NewText("", color.NRGBA{154, 176, 184, 255})
	hint.TextSize = 10
	renderer := &readoutRenderer{row: r, bg: bg, label: label, matrix: matrix, unit: unit, hint: hint}
	for i := range renderer.cells {
		renderer.cells[i] = canvas.NewRaster(func(w, h int) image.Image { return display.DrawVFD("-", inks[2], w, h) })
		renderer.cells[i].ScaleMode = canvas.ImageScalePixels
		renderer.cellLabels[i] = canvas.NewText("", color.NRGBA{154, 176, 184, 255})
		renderer.cellLabels[i].TextSize = 11
		renderer.cells[i].Hide()
		renderer.cellLabels[i].Hide()
	}
	return renderer
}

type readoutRenderer struct {
	row        *readout
	bg         *canvas.Rectangle
	label      *canvas.Text
	matrix     *canvas.Raster
	unit       *unitChip
	last       string
	lastCells  [6]display.Cell
	cells      [6]*canvas.Raster
	cellLabels [6]*canvas.Text
	hint       *canvas.Text
}

func (r *readoutRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	if r.row.portrait {
		r.layoutPortrait(size)
		return
	}
	label := r.row.field.Label
	if r.label.Text != label {
		r.label.Text = label
		r.label.Refresh()
	}
	if !r.row.field.Grid {
		r.unit.Show()
	}
	scale := float32(1)
	if r.row.mobileLayout && size.Width < 600 {
		scale = size.Width / 844
	}
	r.bg.CornerRadius = 12 * scale
	r.unit.scale = scale
	r.label.TextSize = max(float32(8), 13*scale)
	r.hint.TextSize = max(float32(6), 10*scale)
	if r.row.field.Grid {
		r.label.Move(fyne.NewPos(15*scale, (size.Height-18*scale)/2))
		r.label.Resize(fyne.NewSize(90*scale, 18*scale))
		cw := max(float32(1), (size.Width-120*scale)/3)
		ch := size.Height / 2
		for i := range r.cells {
			x, y := 108*scale+float32(i%3)*cw, float32(i/3)*ch
			r.cellLabels[i].TextSize = max(float32(6), 11*scale)
			r.cellLabels[i].Move(fyne.NewPos(x, y+2*scale))
			r.cellLabels[i].Resize(fyne.NewSize(cw-8*scale, 14*scale))
			r.cells[i].Move(fyne.NewPos(x, y+17*scale))
			r.cells[i].Resize(fyne.NewSize(cw-12*scale, max(float32(1), ch-20*scale)))
		}
		return
	}
	labelWidth := float32(108)
	if size.Width < 600 && !r.row.mobileLayout {
		labelWidth = 86
	}
	unitWidth := float32(124)
	if size.Width < 600 && !r.row.mobileLayout {
		unitWidth = 94
	}
	labelWidth *= scale
	unitWidth *= scale
	r.label.TextSize = max(float32(8), 13*scale)
	if size.Height < 75 && !r.row.mobileLayout {
		r.label.TextSize = 11
	}
	if r.label.MinSize().Width > labelWidth-22*scale {
		r.label.TextSize *= (labelWidth - 22*scale) / r.label.MinSize().Width
	}
	r.label.Move(fyne.NewPos(15*scale, (size.Height-r.label.MinSize().Height)/2))
	r.label.Resize(fyne.NewSize(labelWidth-22*scale, r.label.MinSize().Height))
	r.unit.Move(fyne.NewPos(size.Width-unitWidth-12*scale, 7*scale))
	r.unit.Resize(fyne.NewSize(unitWidth, size.Height-14*scale))
	bottom := float32(0)
	if r.row.field.Hint != "" {
		bottom = 16 * scale
	}
	r.hint.Move(fyne.NewPos(labelWidth, size.Height-16*scale))
	r.hint.Resize(fyne.NewSize(max(float32(1), size.Width-labelWidth-12*scale), 14*scale))
	r.matrix.Move(fyne.NewPos(labelWidth, 5*scale))
	r.matrix.Resize(fyne.NewSize(max(1, size.Width-labelWidth-unitWidth-24*scale), max(1, size.Height-10*scale-bottom)))
}
func (r *readoutRenderer) MinSize() fyne.Size {
	if r.row.mobileLayout {
		return fyne.NewSize(300, 30)
	}
	return fyne.NewSize(440, 66)
}
func (r *readoutRenderer) Refresh() {
	field := r.row.field
	if r.hint.Text != field.Hint {
		r.hint.Text = field.Hint
		r.hint.Refresh()
	}
	if field.Hint != "" && !field.Grid {
		r.hint.Show()
	} else {
		r.hint.Hide()
	}
	label := field.Label
	if r.row.portrait && field.Unit != "" && !field.Unknown {
		label += " (" + field.Unit + ")"
	}
	if r.label.Text != label {
		r.label.Text = label
		r.label.Refresh()
	}
	if field.Grid {
		r.matrix.Hide()
		r.unit.Hide()
	} else {
		r.matrix.Show()
		if r.row.portrait && !field.Unknown {
			r.unit.Hide()
		} else {
			r.unit.Show()
		}
	}
	for i := range r.cells {
		if field.Grid {
			cell := field.Cells[i]
			if cell.Label != r.lastCells[i].Label {
				r.cellLabels[i].Text = cell.Label
				r.cellLabels[i].Refresh()
			}
			if cell.Number != r.lastCells[i].Number || cell.Unit != r.lastCells[i].Unit {
				text := cell.Number
				if cell.Unit != "" {
					text += " " + cell.Unit
				}
				r.cells[i].Generator = func(w, h int) image.Image { return display.DrawVFD(text, inks[2], w, h) }
				r.cells[i].Refresh()
			}
			r.lastCells[i] = cell
			r.cells[i].Show()
			r.cellLabels[i].Show()
		} else {
			r.cells[i].Hide()
			r.cellLabels[i].Hide()
		}
	}
	if field.Number != r.last || field.Warning {
		text := field.Number
		ink := inks[int(field.Role)%len(inks)]
		if field.Warning {
			ink = color.NRGBA{255, 117, 117, 255}
		}
		r.matrix.Generator = func(w, h int) image.Image { return display.DrawVFD(text, ink, w, h) }
		r.last = text
		r.matrix.Refresh()
	}
	r.unit.Set(field.Unit, field.Role == display.Secondary, field.Unknown)
	r.Layout(r.row.Size())
}
func (r *readoutRenderer) Objects() []fyne.CanvasObject {
	objects := []fyne.CanvasObject{r.bg, r.label, r.matrix, r.unit, r.hint}
	for i := range r.cells {
		objects = append(objects, r.cellLabels[i], r.cells[i])
	}
	return objects
}
func (r *readoutRenderer) Destroy() {}

type unitChip struct {
	widget.BaseWidget
	text                       string
	scale                      float32
	editable, unknown, focused bool
	tap                        func()
}

func newUnitChip(tap func()) *unitChip { u := &unitChip{tap: tap}; u.ExtendBaseWidget(u); return u }
func (u *unitChip) Set(text string, editable, unknown bool) {
	if u.text == text && u.editable == editable && u.unknown == unknown {
		return
	}
	u.text = text
	u.editable = editable
	u.unknown = unknown
	u.Refresh()
}
func (u *unitChip) Tapped(*fyne.PointEvent) {
	if u.editable && u.tap != nil {
		u.tap()
	}
}
func (u *unitChip) FocusGained() { u.focused = true; u.Refresh() }
func (u *unitChip) FocusLost()   { u.focused = false; u.Refresh() }
func (u *unitChip) TypedRune(r rune) {
	if r == ' ' {
		u.Tapped(nil)
	}
}
func (u *unitChip) TypedKey(key *fyne.KeyEvent) {
	if key.Name == fyne.KeyReturn || key.Name == fyne.KeyEnter {
		u.Tapped(nil)
	}
}
func (u *unitChip) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(color.Transparent)
	bg.CornerRadius = 12
	text := canvas.NewText("", color.NRGBA{191, 215, 220, 255})
	text.Alignment = fyne.TextAlignCenter
	return &unitRenderer{chip: u, bg: bg, text: text}
}

type unitRenderer struct {
	chip *unitChip
	bg   *canvas.Rectangle
	text *canvas.Text
}

func (r *unitRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	scale := r.chip.scale
	if scale <= 0 {
		scale = 1
	}
	r.bg.CornerRadius = 12 * scale
	r.text.TextSize = 26 * scale
	if r.chip.unknown {
		r.text.TextSize = 36 * scale
	}
	if r.text.MinSize().Width > size.Width-8 {
		r.text.TextSize *= (size.Width - 8) / r.text.MinSize().Width
	}
	r.text.Resize(fyne.NewSize(size.Width, r.text.MinSize().Height))
	r.text.Move(fyne.NewPos(0, (size.Height-r.text.MinSize().Height)/2))
}
func (r *unitRenderer) MinSize() fyne.Size { return fyne.NewSize(72, 48) }
func (r *unitRenderer) Refresh() {
	r.text.Text = r.chip.text
	r.bg.FillColor = color.Transparent
	r.text.Color = color.NRGBA{187, 213, 218, 255}
	if r.chip.editable {
		r.bg.FillColor = color.NRGBA{26, 40, 44, 255}
	}
	if r.chip.unknown {
		r.bg.FillColor = color.NRGBA{58, 44, 21, 255}
		r.text.Color = color.NRGBA{255, 210, 119, 255}
	}
	if r.chip.focused {
		r.bg.StrokeWidth = 1
		r.bg.StrokeColor = color.NRGBA{255, 210, 119, 255}
	} else {
		r.bg.StrokeWidth = 0
	}
	r.Layout(r.chip.Size())
	r.bg.Refresh()
	r.text.Refresh()
}
func (r *unitRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.bg, r.text} }
func (r *unitRenderer) Destroy()                     {}

type rowsLayout struct{ mobile bool }

func (l rowsLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	height := float32(0)
	for _, o := range objects {
		if o.Visible() {
			height += o.MinSize().Height + 8
		}
	}
	width := float32(440)
	if l.mobile {
		width = 300
	}
	return fyne.NewSize(width, max(0, height-8))
}
func (l rowsLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	scale, offset := float32(1), float32(0)
	if l.mobile && size.Height > size.Width {
		layoutPortraitRows(objects, size)
		return
	}

	count, rows := 0, 0
	fixed := float32(0)
	for _, o := range objects {
		if !o.Visible() {
			continue
		}
		count++
		if _, ok := o.(*rangeBar); ok {
			fixed += o.MinSize().Height * scale
		} else {
			rows++
		}
	}
	if rows == 0 {
		return
	}
	height := (size.Height - fixed - float32(max(0, count-1))*8*scale) / float32(rows)
	y := offset
	for _, o := range objects {
		if row, ok := o.(*readout); ok {
			row.portrait = false
		}
		if bar, ok := o.(*rangeBar); ok {
			bar.portrait = false
		}
		if !o.Visible() {
			continue
		}
		h := height
		if _, ok := o.(*rangeBar); ok {
			h = o.MinSize().Height * scale
		}
		o.Move(fyne.NewPos(0, y))
		o.Resize(fyne.NewSize(size.Width, h))
		y += h + 8*scale
	}
}
