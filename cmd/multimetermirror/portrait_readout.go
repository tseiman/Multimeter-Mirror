package main

import (
	"fyne.io/fyne/v2"
)

// Portrait puts the description and unit above a full-width measurement.
func (r *readoutRenderer) layoutPortrait(size fyne.Size) {
	r.bg.CornerRadius = 12
	field := r.row.field
	title := field.Label
	if field.Unit != "" && !field.Unknown {
		title += " (" + field.Unit + ")"
	}
	if r.label.Text != title {
		r.label.Text = title
		r.label.Refresh()
	}
	r.label.TextSize = 14
	width := size.Width - 24
	if field.Unknown {
		width -= 58
	}
	r.label.Move(fyne.NewPos(12, 9))
	r.label.Resize(fyne.NewSize(max(float32(1), width), 22))
	if field.Unknown {
		r.unit.scale = .65
		r.unit.Show()
		r.unit.Move(fyne.NewPos(size.Width-62, 4))
		r.unit.Resize(fyne.NewSize(52, 44))
	} else {
		r.unit.Hide()
	}
	top, bottom := float32(48), float32(8)
	if field.Hint != "" && !field.Grid {
		bottom = 28
	}
	r.hint.TextSize = 10
	r.hint.Move(fyne.NewPos(12, size.Height-24))
	r.hint.Resize(fyne.NewSize(size.Width-24, 18))
	r.matrix.Move(fyne.NewPos(12, top))
	r.matrix.Resize(fyne.NewSize(max(float32(1), size.Width-24), max(float32(1), size.Height-top-bottom)))
	if field.Grid {
		cw := (size.Width - 28) / 2
		ch := (size.Height - top - 8) / 3
		for i := range r.cells {
			x, y := float32(12)+float32(i%2)*(cw+4), top+float32(i/2)*ch
			r.cellLabels[i].TextSize = 11
			r.cellLabels[i].Move(fyne.NewPos(x, y))
			r.cellLabels[i].Resize(fyne.NewSize(cw, 15))
			r.cells[i].Move(fyne.NewPos(x, y+16))
			r.cells[i].Resize(fyne.NewSize(cw-4, max(float32(1), ch-19)))
		}
	}
}

func layoutPortraitRows(objects []fyne.CanvasObject, size fyne.Size) {
	base := min(float32(176), max(float32(128), size.Width*.42))
	gap, total, count := float32(10), float32(0), 0
	heights := make([]float32, len(objects))
	for i, object := range objects {
		if !object.Visible() {
			continue
		}
		count++
		height := base
		if row, ok := object.(*readout); ok {
			row.portrait = true
			if row.field.Grid {
				height += 24
			}
		}
		if bar, ok := object.(*rangeBar); ok {
			bar.portrait = true
			height = 26
		}
		heights[i] = height
		total += height
	}
	total += float32(max(0, count-1)) * gap
	fit := float32(1)
	if total > size.Height {
		fit = size.Height / total
	}
	y := max(float32(0), (size.Height-total*fit)/2)
	for i, object := range objects {
		if !object.Visible() {
			continue
		}
		object.Move(fyne.NewPos(0, y))
		object.Resize(fyne.NewSize(size.Width, heights[i]*fit))

		y += (heights[i] + gap) * fit
	}
}
