package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
)

// Keep controls usable in portrait without imposing the desktop header width.
type mobileHeaderLayout struct {
	title     *canvas.Text
	status    *canvas.Text
	landscape bool
}

func (l mobileHeaderLayout) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(300, 44) }
func (l mobileHeaderLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	fontSize := float32(20)
	if size.Width < 600 {
		fontSize = 16
	}
	if l.title.TextSize != fontSize {
		l.title.TextSize = fontSize
		l.title.Refresh()
	}
	controls := objects[1]
	width := controls.MinSize().Width
	controls.Move(fyne.NewPos(size.Width-width, 0))
	controls.Resize(fyne.NewSize(width, size.Height))
	l.title.Move(fyne.NewPos(0, (size.Height-l.title.MinSize().Height)/2))
	titleWidth := max(float32(1), size.Width-width-8)
	if l.landscape {
		titleWidth = min(titleWidth, l.title.MinSize().Width)
		left, right := titleWidth+8, size.Width-width-8
		l.status.TextSize = 11
		available := max(float32(1), right-left)
		if l.status.MinSize().Width > available {
			l.status.TextSize *= available / l.status.MinSize().Width
		}
		l.status.Move(fyne.NewPos(left, (size.Height-l.status.MinSize().Height)/2))
		l.status.Resize(fyne.NewSize(available, l.status.MinSize().Height))
	}
	l.title.Resize(fyne.NewSize(titleWidth, l.title.MinSize().Height))
}

// Landscape uses the existing header for status instead of reserving a bottom row.
type mobileDashboardLayout struct{ header *mobileHeaderLayout }

func (l mobileDashboardLayout) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(300, 140) }
func (l mobileDashboardLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	header, footer, rows := objects[0], objects[1], objects[2]
	landscape := size.Width > size.Height
	l.header.landscape = landscape
	top, gap := float32(44), float32(4)
	bottom := float32(0)
	if landscape {
		footer.Hide()
		l.header.status.Show()
	} else {
		footer.Show()
		l.header.status.Hide()
		bottom = footer.MinSize().Height + gap
	}
	header.Move(fyne.NewPos(0, 0))
	header.Resize(fyne.NewSize(size.Width, top))
	// Relayout the header even when only orientation/status visibility changed.
	if box, ok := header.(*fyne.Container); ok {
		box.Layout.Layout(box.Objects, box.Size())
	}
	if !landscape {
		footer.Move(fyne.NewPos(0, size.Height-footer.MinSize().Height))
		footer.Resize(fyne.NewSize(size.Width, footer.MinSize().Height))
	}
	rows.Move(fyne.NewPos(0, top+gap))
	rows.Resize(fyne.NewSize(size.Width, max(float32(1), size.Height-top-gap-bottom)))
}
