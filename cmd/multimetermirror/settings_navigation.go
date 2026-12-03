package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"image/color"
)

type settingsSection struct {
	Text     string
	Icon     fyne.Resource
	Content  fyne.CanvasObject
	disabled bool
}

func (s *settingsSection) Disabled() bool { return s.disabled }

// Mobile navigation never hides main sections behind an overflow menu.
type settingsSections struct {
	Items   []*settingsSection
	view    fyne.CanvasObject
	native  *container.AppTabs
	current int
	cards   []*touchSectionButton
	host    *fyne.Container
}

func newSettingsSections(mobile bool, items ...*container.TabItem) *settingsSections {
	s := &settingsSections{}
	for _, item := range items {
		s.Items = append(s.Items, &settingsSection{Text: item.Text, Icon: item.Icon, Content: item.Content})
	}
	if !mobile {
		s.native = container.NewAppTabs(items...)
		s.view = s.native
		return s
	}
	s.host = container.NewStack()
	nav := container.NewWithoutLayout()
	for index, item := range s.Items {
		card := &touchSectionButton{text: item.Text, icon: item.Icon, tap: func() { s.SelectIndex(index) }}
		card.ExtendBaseWidget(card)
		s.cards = append(s.cards, card)
		nav.Add(card)
		s.host.Add(item.Content)
	}
	s.view = container.New(touchSectionsLayout{navigation: nav}, nav, s.host)
	s.SelectIndex(0)
	return s
}
func (s *settingsSections) SelectedIndex() int {
	if s.native != nil {
		return s.native.SelectedIndex()
	}
	return s.current
}
func (s *settingsSections) SelectIndex(index int) {
	if index < 0 || index >= len(s.Items) || s.Items[index].disabled {
		return
	}
	s.current = index
	if s.native != nil {
		s.native.SelectIndex(index)
		return
	}
	for i, item := range s.Items {
		if i == index {
			item.Content.Show()
		} else {
			item.Content.Hide()
		}
		s.cards[i].selected = i == index
		s.cards[i].Refresh()
	}
	s.host.Refresh()
}
func (s *settingsSections) DisableIndex(index int) {
	s.Items[index].disabled = true
	if s.native != nil {
		s.native.DisableIndex(index)
	} else {
		s.cards[index].Disable()
	}
}
func (s *settingsSections) EnableIndex(index int) {
	s.Items[index].disabled = false
	if s.native != nil {
		s.native.EnableIndex(index)
	} else {
		s.cards[index].Enable()
	}
}

type touchSectionsLayout struct{ navigation *fyne.Container }

func (l touchSectionsLayout) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(200, 100) }
func (l touchSectionsLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	nav, host := objects[0], objects[1]
	columns := 2
	if size.Width > size.Height && size.Width >= 480 {
		columns = 1
		nav.Move(fyne.NewPos(0, 0))
		nav.Resize(fyne.NewSize(104, size.Height))
		host.Move(fyne.NewPos(116, 0))
		host.Resize(fyne.NewSize(max(float32(1), size.Width-116), size.Height))
	} else {
		nav.Move(fyne.NewPos(0, 0))
		nav.Resize(fyne.NewSize(size.Width, 144))
		host.Move(fyne.NewPos(0, 156))
		host.Resize(fyne.NewSize(size.Width, max(float32(1), size.Height-156)))
	}
	rows := (len(l.navigation.Objects) + columns - 1) / columns
	gap := float32(8)
	if columns == 1 && rows > 1 {
		gap = min(gap, max(float32(0), (nav.Size().Height-float32(rows)*44)/float32(rows-1)-.25))
	}
	width := (nav.Size().Width - float32(columns-1)*gap) / float32(columns)
	height := (nav.Size().Height - float32(rows-1)*gap) / float32(rows)
	for i, card := range l.navigation.Objects {
		card.Move(fyne.NewPos(float32(i%columns)*(width+gap), float32(i/columns)*(height+gap)))
		card.Resize(fyne.NewSize(width, height))
	}
}

type touchSectionButton struct {
	widget.DisableableWidget
	text              string
	icon              fyne.Resource
	selected, focused bool
	tap               func()
}

func (b *touchSectionButton) Tapped(*fyne.PointEvent) {
	if !b.Disabled() {
		b.tap()
	}
}
func (b *touchSectionButton) FocusGained() { b.focused = true; b.Refresh() }
func (b *touchSectionButton) FocusLost()   { b.focused = false; b.Refresh() }
func (b *touchSectionButton) TypedRune(r rune) {
	if r == ' ' {
		b.Tapped(nil)
	}
}
func (b *touchSectionButton) TypedKey(key *fyne.KeyEvent) {
	if key.Name == fyne.KeyReturn || key.Name == fyne.KeyEnter {
		b.Tapped(nil)
	}
}
func (b *touchSectionButton) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(color.NRGBA{25, 42, 47, 255})
	bg.CornerRadius = 10
	icon := canvas.NewImageFromResource(b.icon)
	label := canvas.NewText(b.text, color.NRGBA{220, 231, 235, 255})
	label.TextSize = 13
	label.TextStyle.Bold = true
	label.Alignment = fyne.TextAlignCenter
	return &touchSectionRenderer{button: b, bg: bg, icon: icon, label: label}
}

type touchSectionRenderer struct {
	button *touchSectionButton
	bg     *canvas.Rectangle
	icon   *canvas.Image
	label  *canvas.Text
}

func (r *touchSectionRenderer) MinSize() fyne.Size { return fyne.NewSize(96, 44) }
func (r *touchSectionRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	iconSize := min(float32(28), max(float32(20), size.Height-30))
	top := (size.Height - iconSize - 22) / 2
	r.icon.Move(fyne.NewPos((size.Width-iconSize)/2, top))
	r.icon.Resize(fyne.NewSize(iconSize, iconSize))
	r.label.Move(fyne.NewPos(0, top+iconSize+4))
	r.label.Resize(fyne.NewSize(size.Width, 18))
}
func (r *touchSectionRenderer) Refresh() {
	r.bg.FillColor = color.NRGBA{25, 42, 47, 255}
	r.bg.StrokeWidth = 0
	r.label.Color = color.NRGBA{220, 231, 235, 255}
	r.icon.Translucency = 0
	if r.button.selected {
		r.bg.FillColor = color.NRGBA{30, 65, 61, 255}
		r.bg.StrokeWidth = 1
		r.bg.StrokeColor = color.NRGBA{139, 255, 209, 255}
		r.label.Color = color.NRGBA{139, 255, 209, 255}
	}
	if r.button.Disabled() {
		r.label.Color = color.NRGBA{110, 126, 133, 255}
		r.icon.Translucency = .6
	}
	if r.button.focused {
		r.bg.StrokeWidth = 2
		r.bg.StrokeColor = color.NRGBA{139, 255, 209, 255}
	}
	r.Layout(r.button.Size())
	r.bg.Refresh()
	r.icon.Refresh()
	r.label.Refresh()
}
func (r *touchSectionRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.bg, r.icon, r.label}
}
func (r *touchSectionRenderer) Destroy() {}

type touchFooterLayout struct{}

func (touchFooterLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	width := float32(16)
	for _, object := range objects {
		width += max(float32(72), object.MinSize().Width)
	}
	return fyne.NewSize(width, 52)
}
func (touchFooterLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	reset, cancel, ok := objects[0], objects[1], objects[2]
	rw, cw, ow := max(float32(72), reset.MinSize().Width), max(float32(72), cancel.MinSize().Width), max(float32(72), ok.MinSize().Width)
	reset.Move(fyne.NewPos(0, 0))
	reset.Resize(fyne.NewSize(rw, size.Height))
	cancel.Move(fyne.NewPos(size.Width-cw-ow-8, 0))
	cancel.Resize(fyne.NewSize(cw, size.Height))
	ok.Move(fyne.NewPos(size.Width-ow, 0))
	ok.Resize(fyne.NewSize(ow, size.Height))
}
