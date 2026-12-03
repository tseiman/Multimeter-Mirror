package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
)

// Keep controls usable in portrait without imposing the desktop header width.
type mobileHeaderLayout struct{ title *canvas.Text }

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
	l.title.Resize(fyne.NewSize(max(float32(1), size.Width-width-8), l.title.MinSize().Height))
}
