package main

import (
	"image/color"
	"runtime"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// settingsToggle presents the same draft value as an iOS switch or desktop check.
type settingsToggle struct {
	widget.BaseWidget
	CanvasObject fyne.CanvasObject
	Checked      bool
	set          func(bool)
}

func newSettingsToggle(text string) *settingsToggle {
	return newPlatformToggle(text, runtime.GOOS == "ios")
}
func newPlatformToggle(text string, ios bool) *settingsToggle {
	control := &settingsToggle{}
	if ios {
		toggle := &iosSwitch{text: text, changed: func(value bool) { control.Checked = value }}
		toggle.ExtendBaseWidget(toggle)
		control.CanvasObject = toggle
		control.set = toggle.SetChecked
	} else {
		check := widget.NewCheck(text, func(value bool) { control.Checked = value })
		control.CanvasObject = check
		control.set = check.SetChecked
	}
	control.ExtendBaseWidget(control)
	return control
}
func (c *settingsToggle) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(c.CanvasObject)
}

func (c *settingsToggle) SetChecked(value bool) { c.Checked = value; c.set(value) }

type iosSwitch struct {
	widget.BaseWidget
	text             string
	checked, focused bool
	changed          func(bool)
}

func (s *iosSwitch) SetChecked(value bool)   { s.checked = value; s.changed(value); s.Refresh() }
func (s *iosSwitch) Tapped(*fyne.PointEvent) { s.SetChecked(!s.checked) }
func (s *iosSwitch) FocusGained()            { s.focused = true; s.Refresh() }
func (s *iosSwitch) FocusLost()              { s.focused = false; s.Refresh() }
func (s *iosSwitch) TypedRune(r rune) {
	if r == ' ' {
		s.Tapped(nil)
	}
}
func (s *iosSwitch) TypedKey(key *fyne.KeyEvent) {
	if key.Name == fyne.KeyReturn || key.Name == fyne.KeyEnter {
		s.Tapped(nil)
	}
}
func (s *iosSwitch) CreateRenderer() fyne.WidgetRenderer {
	label := widget.NewLabel(s.text)
	label.Wrapping = fyne.TextWrapWord
	track := canvas.NewRectangle(color.NRGBA{65, 73, 80, 255})
	track.CornerRadius = 16
	thumb := canvas.NewCircle(color.NRGBA{255, 255, 255, 255})
	return &iosSwitchRenderer{switcher: s, label: label, track: track, thumb: thumb}
}

type iosSwitchRenderer struct {
	switcher *iosSwitch
	label    *widget.Label
	track    *canvas.Rectangle
	thumb    *canvas.Circle
}

func (r *iosSwitchRenderer) MinSize() fyne.Size { return fyne.NewSize(300, 44) }
func (r *iosSwitchRenderer) Layout(size fyne.Size) {
	r.label.Move(fyne.NewPos(0, 0))
	r.label.Resize(fyne.NewSize(max(float32(1), size.Width-66), size.Height))
	y := (size.Height - 32) / 2
	r.track.Move(fyne.NewPos(size.Width-54, y))
	r.track.Resize(fyne.NewSize(52, 32))
	x := size.Width - 52
	if r.switcher.checked {
		x += 20
	}
	r.thumb.Move(fyne.NewPos(x, y+2))
	r.thumb.Resize(fyne.NewSize(28, 28))
}
func (r *iosSwitchRenderer) Refresh() {
	r.track.FillColor = color.NRGBA{65, 73, 80, 255}
	if r.switcher.checked {
		r.track.FillColor = color.NRGBA{48, 209, 88, 255}
	}
	r.track.StrokeWidth = 0
	if r.switcher.focused {
		r.track.StrokeWidth = 1
		r.track.StrokeColor = color.White
	}
	r.Layout(r.switcher.Size())
	r.track.Refresh()
	r.thumb.Refresh()
	r.label.Refresh()
}
func (r *iosSwitchRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.label, r.track, r.thumb}
}
func (r *iosSwitchRenderer) Destroy() {}
