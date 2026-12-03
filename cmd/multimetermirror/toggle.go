package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// settingsToggle presents a draft boolean as a switch on every platform.
type settingsToggle struct {
	widget.BaseWidget
	CanvasObject fyne.CanvasObject
	Checked      bool
	set          func(bool)
}

func newSettingsToggle(text string) *settingsToggle {
	control := &settingsToggle{}
	toggle := &settingsSwitch{text: text, changed: func(value bool) { control.Checked = value }}
	toggle.ExtendBaseWidget(toggle)
	control.CanvasObject = toggle
	control.set = toggle.SetChecked
	control.ExtendBaseWidget(control)
	return control
}
func (c *settingsToggle) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(c.CanvasObject)
}

func (c *settingsToggle) SetChecked(value bool) { c.Checked = value; c.set(value) }

type settingsSwitch struct {
	widget.BaseWidget
	text             string
	checked, focused bool
	changed          func(bool)
}

func (s *settingsSwitch) SetChecked(value bool)   { s.checked = value; s.changed(value); s.Refresh() }
func (s *settingsSwitch) Tapped(*fyne.PointEvent) { s.SetChecked(!s.checked) }
func (s *settingsSwitch) FocusGained()            { s.focused = true; s.Refresh() }
func (s *settingsSwitch) FocusLost()              { s.focused = false; s.Refresh() }
func (s *settingsSwitch) TypedRune(r rune) {
	if r == ' ' {
		s.Tapped(nil)
	}
}
func (s *settingsSwitch) TypedKey(key *fyne.KeyEvent) {
	if key.Name == fyne.KeyReturn || key.Name == fyne.KeyEnter {
		s.Tapped(nil)
	}
}
func (s *settingsSwitch) CreateRenderer() fyne.WidgetRenderer {
	label := widget.NewLabel(s.text)
	label.Wrapping = fyne.TextWrapWord
	track := canvas.NewRectangle(color.NRGBA{65, 73, 80, 255})
	track.CornerRadius = 16
	thumb := canvas.NewCircle(color.NRGBA{255, 255, 255, 255})
	return &settingsSwitchRenderer{switcher: s, label: label, track: track, thumb: thumb}
}

type settingsSwitchRenderer struct {
	switcher *settingsSwitch
	label    *widget.Label
	track    *canvas.Rectangle
	thumb    *canvas.Circle
}

func (r *settingsSwitchRenderer) MinSize() fyne.Size {
	return fyne.NewSize(140, max(float32(44), r.label.MinSize().Height))
}
func (r *settingsSwitchRenderer) Layout(size fyne.Size) {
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
func (r *settingsSwitchRenderer) Refresh() {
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
func (r *settingsSwitchRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.label, r.track, r.thumb}
}
func (r *settingsSwitchRenderer) Destroy() {}
