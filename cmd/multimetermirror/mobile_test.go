package main

import (
	"image/png"
	"os"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/tseiman/Multimeter-Mirror/internal/display"
	"github.com/tseiman/Multimeter-Mirror/internal/i18n"
	"github.com/tseiman/Multimeter-Mirror/internal/meter"
)

func TestLandscapeDashboardAndUnitOverlay(t *testing.T) {
	previous := i18n.Language()
	t.Cleanup(func() { i18n.SetLocale(previous) })
	for _, language := range []string{"de", "en"} {
		t.Run(language, func(t *testing.T) { i18n.SetLocale(language); checkLandscapeDashboardAndUnitOverlay(t) })
	}
}

func checkLandscapeDashboardAndUnitOverlay(t *testing.T) {
	application := test.NewApp()
	defer application.Quit()
	application.Settings().SetTheme(meterTheme{})
	window := test.NewWindow(nil)
	defer window.Close()
	d := newDashboard(application, window)
	window.SetContent(d.root)
	window.Resize(fyne.NewSize(844, 390))
	window.SetPadded(false)
	d.apply(display.Snapshot{Connected: true, Demo: true, SecondaryAvailable: true, Status: "DEMO", Range: display.MakeRange(6.0023, meter.State{Function: "VOLT", Range: 40}), Fields: []display.Field{
		display.MainField(6.0023, meter.State{Function: "VOLT"}),
		display.SecondField(0.012345, display.SecondaryMeaning{}),
		display.PowerField(6.0023 * 0.012345),
	}})
	d.setRangeVisible(true)
	if !d.rangeBar.Visible() {
		t.Fatal("range bar did not toggle on")
	}
	if d.rangeBar.Position().Y < d.rows[0].Position().Y+d.rows[0].Size().Height || d.rangeBar.Position().Y+d.rangeBar.Size().Height > d.rows[1].Position().Y {
		t.Fatal("range bar not between main and second value")
	}
	if !application.Preferences().Bool("showRange") {
		t.Fatal("range preference not saved")
	}
	if !d.captureButton.Disabled() {
		t.Fatal("demo must not allow a fake instrument screenshot")
	}
	for _, row := range d.rows {
		if !row.Visible() {
			t.Fatal("a measurement row is hidden")
		}
		if row.Size().Height < 60 {
			t.Fatalf("row too small: %v", row.Size())
		}
	}
	save := func(path string) {
		if path == "" {
			return
		}
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, window.Canvas().Capture()); err != nil {
			t.Fatal(err)
		}
	}
	save(os.Getenv("HMC_PREVIEW"))
	test.Tap(d.rows[1])
	if len(window.Canvas().Overlays().List()) == 0 {
		t.Fatal("tapping second value did not open the unit overlay")
	}
	save(os.Getenv("HMC_UNIT_PREVIEW"))
	if d.engine.Meaning().Valid() {
		t.Fatal("opening a menu guessed a unit")
	}
	var unitA, saveButton *widget.Button
	var prefix, signal *widget.Select
	visited := map[fyne.CanvasObject]bool{}
	var walk func(fyne.CanvasObject)
	walk = func(object fyne.CanvasObject) {
		if object == nil || visited[object] {
			return
		}
		visited[object] = true
		switch value := object.(type) {
		case *widget.Button:
			if value.Text == "A" {
				unitA = value
			}
			if value.Text == i18n.T("Apply") {
				saveButton = value
			}
		case *widget.Select:
			for _, option := range value.Options {
				if option == i18n.T("no prefix") {
					prefix = value
				}
				if option == "AC+DC" {
					signal = value
				}
			}
		}
		if c, ok := object.(*fyne.Container); ok {
			for _, child := range c.Objects {
				walk(child)
			}
		}
		if w, ok := object.(fyne.Widget); ok {
			for _, child := range test.WidgetRenderer(w).Objects() {
				walk(child)
			}
		}
	}
	for _, overlay := range window.Canvas().Overlays().List() {
		walk(overlay)
	}
	if unitA == nil || saveButton == nil || prefix == nil || signal == nil {
		t.Fatal("unit dialog controls missing")
	}
	if !saveButton.Disabled() {
		t.Fatal("unit confirmation enabled without explicit choice")
	}
	test.Tap(unitA)
	prefix.SetSelected("m")
	signal.SetSelected("DC")
	test.Tap(saveButton)
	meaning := d.engine.Meaning()
	if meaning.Unit != "A" || meaning.Prefix != "m" || meaning.Signal != "DC" {
		t.Fatalf("manual choice lost: %+v", meaning)
	}
	if len(window.Canvas().Overlays().List()) != 0 {
		t.Fatal("selection overlay did not close")
	}
	if path := os.Getenv("HMC_CONFIGURED_PREVIEW"); path != "" {
		snapshot := d.latest
		snapshot.Meaning = meaning
		snapshot.Fields = append([]display.Field(nil), snapshot.Fields...)
		snapshot.Fields[1] = display.SecondField(0.012345, meaning)
		d.apply(snapshot)
		save(path)
	}
}

func TestEscapeLeavesFullScreen(t *testing.T) {
	application := test.NewApp()
	defer application.Quit()
	window := test.NewWindow(nil)
	defer window.Close()
	d := newDashboard(application, window)
	window.SetContent(d.root)
	window.SetFullScreen(true)
	window.Canvas().OnTypedKey()(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if window.FullScreen() {
		t.Fatal("Escape did not leave full screen")
	}
	window.Canvas().OnTypedKey()(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if window.FullScreen() {
		t.Fatal("Escape entered full screen")
	}
}

func TestDisconnectedVersionAndStoredRange(t *testing.T) {
	application := test.NewApp()
	defer application.Quit()
	application.Preferences().SetBool("showRange", true)
	window := test.NewWindow(nil)
	defer window.Close()
	d := newDashboard(application, window)
	if !d.rangeBar.Visible() {
		t.Fatal("stored range preference lost")
	}
	if d.footer.Text != i18n.T("Disconnected")+" · v"+appVersion {
		t.Fatal(d.footer.Text)
	}
}

func TestManualLayoutSettingsAndPersistence(t *testing.T) {
	previous := i18n.Language()
	t.Cleanup(func() { i18n.SetLocale(previous) })
	for _, language := range []string{"de", "en"} {
		t.Run(language, func(t *testing.T) {
			i18n.SetLocale(language)
			application := test.NewApp()
			defer application.Quit()
			window := test.NewWindow(nil)
			defer window.Close()
			window.Resize(fyne.NewSize(844, 390))
			d := newDashboard(application, window)
			window.SetContent(d.root)
			d.deviceMenu()
			s := d.settings
			if !s.source.Disabled() || !s.tabs.Items[1].Disabled() {
				t.Fatal("MEAS enabled in Auto")
			}
			s.layout.SetSelected("Man 3")
			s.source.SetSelected(display.MeasStatistics.Label())
			if s.source.Disabled() || s.tabs.Items[1].Disabled() || d.engine.DisplayConfig().Mode != display.LayoutAuto {
				t.Fatal("draft applied before OK")
			}
			test.Tap(s.ok)
			if d.settings != nil || d.engine.DisplayConfig().Mode != display.LayoutThree || d.engine.DisplayConfig().Meas != display.MeasStatistics {
				t.Fatal("OK did not apply settings")
			}
			second := test.NewWindow(nil)
			defer second.Close()
			restored := newDashboard(application, second)
			if restored.engine.DisplayConfig() != d.engine.DisplayConfig() {
				t.Fatal("settings not restored")
			}
			d.deviceMenu()
			s = d.settings
			s.layout.SetSelected("Man 1")
			test.Tap(s.cancel)
			if d.engine.DisplayConfig().Mode != display.LayoutThree {
				t.Fatal("Cancel applied draft")
			}
			d.deviceMenu()
			s = d.settings
			test.Tap(s.reset)
			if s.config.Mode != display.LayoutAuto || d.engine.DisplayConfig().Mode != display.LayoutThree {
				t.Fatal("Reset must edit draft only")
			}
			test.Tap(s.cancel)
			d.deviceMenu()
			s = d.settings
			test.Tap(s.reset)
			test.Tap(s.ok)
			if d.engine.DisplayConfig().Mode != display.LayoutAuto {
				t.Fatal("Reset + OK did not restore defaults")
			}
		})
	}
}

func TestStatisticsGridRenderer(t *testing.T) {
	application := test.NewApp()
	defer application.Quit()
	application.Settings().SetTheme(meterTheme{})
	window := test.NewWindow(nil)
	defer window.Close()
	row := newReadout(display.Power, nil)
	var calculation display.LocalMeas
	var field display.Field
	for _, value := range []float64{.001, .002, .003} {
		field = calculation.Evaluate(display.RawReading{Primary: value, State: meter.State{Function: "VOLT"}}, display.DisplayConfig{Mode: display.LayoutThree, Meas: display.MeasStatistics})
	}
	window.SetContent(row)
	window.Resize(fyne.NewSize(984, 100))
	row.Set(field)
	renderer := test.WidgetRenderer(row).(*readoutRenderer)
	if renderer.matrix.Visible() || renderer.unit.Visible() {
		t.Fatal("scalar display visible over statistics")
	}
	for i := range renderer.cells {
		if !renderer.cells[i].Visible() || renderer.cellLabels[i].Text == "" {
			t.Fatal("statistics cell missing")
		}
	}
	if path := os.Getenv("HMC_STATS_PREVIEW"); path != "" {
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, window.Canvas().Capture()); err != nil {
			t.Fatal(err)
		}
	}
}

func TestMeasParametersAreEditableAndPersisted(t *testing.T) {
	for _, source := range display.MeasSources {
		t.Run(string(source), func(t *testing.T) {
			application := test.NewApp()
			defer application.Quit()
			window := test.NewWindow(nil)
			defer window.Close()
			window.Resize(fyne.NewSize(844, 390))
			d := newDashboard(application, window)
			window.SetContent(d.root)
			d.setDisplayConfig(display.DisplayConfig{Mode: display.LayoutThree, Meas: source})
			d.measMenu()
			s := d.settings
			if s.tabs.SelectedIndex() != 1 {
				t.Fatal("MEAS did not open its settings section")
			}
			var walk func(fyne.CanvasObject)
			walk = func(object fyne.CanvasObject) {
				if control, ok := object.(*widget.Select); ok {
					for _, option := range control.Options {
						if option == "V" {
							control.SetSelected("V")
							break
						}
					}
				}
				if c, ok := object.(*fyne.Container); ok {
					for _, child := range c.Objects {
						walk(child)
					}
				}
				if form, ok := object.(*widget.Form); ok {
					for _, item := range form.Items {
						walk(item.Widget)
					}
				}
			}
			walk(s.parameters)
			test.Tap(s.ok)
			if d.settings != nil {
				t.Fatal("MEAS parameters not accepted")
			}
			if options := loadMeasOptions(application.Preferences().String("measOptions")); options != d.engine.DisplayConfig().Options {
				t.Fatal("MEAS options not saved")
			}
		})
	}
}

func TestBackgroundDisconnectDefaultsOffAndPersists(t *testing.T) {
	application := test.NewApp()
	defer application.Quit()
	window := test.NewWindow(nil)
	defer window.Close()
	window.Resize(fyne.NewSize(844, 390))
	d := newDashboard(application, window)
	window.SetContent(d.root)
	d.deviceMenu()
	s := d.settings
	if s.background.Checked {
		t.Fatal("background disconnect must default off")
	}
	s.background.SetChecked(true)
	test.Tap(s.cancel)
	if application.Preferences().Bool("disconnectInBackground") {
		t.Fatal("Cancel saved background preference")
	}
	d.deviceMenu()
	s = d.settings
	s.background.SetChecked(true)
	test.Tap(s.ok)
	if !application.Preferences().Bool("disconnectInBackground") {
		t.Fatal("background preference not saved")
	}
	d.deviceMenu()
	s = d.settings
	if !s.background.Checked {
		t.Fatal("background preference not restored")
	}
	s.close()
}

func TestSettingsSectionsAndActions(t *testing.T) {
	previous := i18n.Language()
	defer i18n.SetLocale(previous)
	for _, language := range []string{"de", "en"} {
		t.Run(language, func(t *testing.T) {
			i18n.SetLocale(language)
			application := test.NewApp()
			defer application.Quit()
			application.Settings().SetTheme(meterTheme{})
			window := test.NewWindow(nil)
			defer window.Close()
			window.Resize(fyne.NewSize(844, 390))
			d := newDashboard(application, window)
			window.SetContent(d.root)
			d.setDisplayConfig(display.DisplayConfig{Mode: display.LayoutThree, Meas: display.MeasStatistics})
			d.deviceMenu()
			s := d.settings
			if s.popup.Size() != window.Canvas().Size() {
				t.Fatalf("settings do not fill canvas: %v vs %v", s.popup.Size(), window.Canvas().Size())
			}
			window.Resize(fyne.NewSize(1000, 430))
			if s.popup.Size() != window.Canvas().Size() {
				t.Fatal("settings did not grow with window")
			}
			window.Resize(fyne.NewSize(844, 390))
			if s.popup.Size() != window.Canvas().Size() {
				t.Fatal("settings did not shrink with window")
			}
			if len(s.tabs.Items) != 4 {
				t.Fatal("settings sections missing")
			}
			s.tabs.SelectIndex(2)
			s.host.SetText("")
			test.Tap(s.connect)
			if s.closed || d.settings != s || s.info.Text == "" {
				t.Fatal("invalid Connect closed settings or did not report error")
			}
			test.Tap(s.disconnect)
			if s.closed || d.settings != s {
				t.Fatal("Disconnect closed settings")
			}
			s.host.SetText("R-HMC8012-00082.local")
			if prefix := os.Getenv("HMC_SETTINGS_PREVIEW"); prefix != "" {
				for index, section := range []string{"display", "meas", "connection", "demo"} {
					s.tabs.SelectIndex(index)
					f, err := os.Create(prefix + "-" + language + "-" + section + ".png")
					if err != nil {
						t.Fatal(err)
					}
					err = png.Encode(f, window.Canvas().Capture())
					f.Close()
					if err != nil {
						t.Fatal(err)
					}
				}
			}
			s.close()
		})
	}
}

func TestRangeFormattingPreferenceUsesOKAndPersists(t *testing.T) {
	application := test.NewApp()
	defer application.Quit()
	window := test.NewWindow(nil)
	defer window.Close()
	window.Resize(fyne.NewSize(844, 390))
	d := newDashboard(application, window)
	window.SetContent(d.root)
	d.deviceMenu()
	s := d.settings
	if !s.rangeFormat.Checked {
		t.Fatal("range formatting must default on")
	}
	s.rangeFormat.SetChecked(false)
	test.Tap(s.cancel)
	if !d.engine.DisplayConfig().FormatByRange {
		t.Fatal("Cancel applied range format")
	}
	d.deviceMenu()
	s = d.settings
	s.rangeFormat.SetChecked(false)
	test.Tap(s.ok)
	restored := newDashboard(application, window)
	if restored.engine.DisplayConfig().FormatByRange {
		t.Fatal("explicit disabled preference not persisted")
	}
}

func TestIOSSettingsUseSwitches(t *testing.T) {
	application := test.NewApp()
	defer application.Quit()
	control := newSettingsToggle("Example")
	toggle, ok := control.CanvasObject.(*settingsSwitch)
	if !ok {
		t.Fatal("iOS control is not a switch")
	}
	test.Tap(toggle)
	if !control.Checked {
		t.Fatal("switch did not enable")
	}
	toggle.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if control.Checked {
		t.Fatal("keyboard did not toggle switch")
	}
	control.SetChecked(true)
	if !toggle.checked {
		t.Fatal("programmatic switch value not reflected")
	}
	if _, ok := newSettingsToggle("Example").CanvasObject.(*settingsSwitch); !ok {
		t.Fatal("desktop control is not a switch")
	}
}

func TestIOSSwitchRendering(t *testing.T) {
	application := test.NewApp()
	defer application.Quit()
	application.Settings().SetTheme(meterTheme{})
	window := test.NewWindow(nil)
	defer window.Close()
	window.Resize(fyne.NewSize(844, 180))
	first := newSettingsToggle("Zahlenformat und Einheit gemäß Gerätebereich")
	second := newSettingsToggle("Beim Wechsel in den Hintergrund trennen")
	first.SetChecked(true)
	window.SetContent(container.NewVBox(first, second))
	if len(test.WidgetRenderer(first).Objects()) != 1 {
		t.Fatal("switch wrapper is not rendered")
	}
	if path := os.Getenv("HMC_SWITCH_PREVIEW"); path != "" {
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, window.Canvas().Capture()); err != nil {
			t.Fatal(err)
		}
	}
}

func TestIOSPortraitReadoutsCenteredAndRotate(t *testing.T) {
	previous := i18n.Language()
	defer i18n.SetLocale(previous)
	i18n.SetLocale("de")
	application := test.NewApp()
	defer application.Quit()
	application.Settings().SetTheme(meterTheme{})
	window := test.NewWindow(nil)
	defer window.Close()
	window.Resize(fyne.NewSize(390, 844))
	d := newDashboardForLayout(application, window, true)
	window.SetContent(d.root)
	d.setDisplayConfig(display.DisplayConfig{Mode: display.LayoutThree, Meas: display.MeasPower})
	meaning := display.SecondaryMeaning{Unit: "A", Prefix: "m", Signal: "DC"}
	state := meter.State{Function: "VOLT", Range: 40, ADC: "SLOW"}
	d.apply(display.Snapshot{Connected: true, Demo: true, Meaning: meaning, MeasSource: display.MeasPower, Range: display.MakeRange(6.0023, state), Fields: []display.Field{
		display.MainField(6.0023, state), display.SecondField(.012345, meaning), display.PowerField(.0740984),
	}})
	d.setRangeVisible(true)
	for _, size := range []fyne.Size{fyne.NewSize(390, 844), fyne.NewSize(844, 390), fyne.NewSize(390, 844)} {
		window.Resize(size)
		portrait := size.Height > size.Width
		if d.footer.Visible() != portrait || d.landscapeStatus.Visible() == portrait {
			t.Fatal("status line did not move with orientation")
		}
		if !portrait {
			position := application.Driver().AbsolutePositionForObject(d.landscapeStatus)
			if position.Y > 48 {
				t.Fatal("landscape status is not in the header")
			}
		}
		for _, row := range d.rows {
			if !row.Visible() || row.Size().Height < 25 || row.Size().Width > size.Width {
				t.Fatalf("invalid mobile readout size: %v", row.Size())
			}
			renderer := test.WidgetRenderer(row).(*readoutRenderer)
			if renderer.matrix.Size().Width < 100 || renderer.unit.Visible() && renderer.unit.Position().X+renderer.unit.Size().Width > row.Size().Width {
				t.Fatal("portrait measurement clipped")
			}
		}
		if size.Height > size.Width {
			first, last := d.rows[0], d.rows[2]
			for _, row := range d.rows {
				renderer := test.WidgetRenderer(row).(*readoutRenderer)
				if row.Size().Height < 120 || renderer.matrix.Size().Width < row.Size().Width-25 {
					t.Fatal("portrait does not use a large full-width measurement")
				}
				if renderer.matrix.Position().Y < renderer.label.Position().Y+renderer.label.Size().Height {
					t.Fatal("portrait header overlaps value")
				}
			}
			if first.Position().Y < 20 || last.Position().Y+last.Size().Height > size.Height-60 {
				t.Fatal("portrait readouts extend outside available height")
			}
			center := (first.Position().Y + last.Position().Y + last.Size().Height) / 2
			// Header/footer leave a small, fixed offset from the whole-screen midpoint.
			if center < size.Height/2-70 || center > size.Height/2+30 {
				t.Fatalf("readout block not vertically centered: %v", center)
			}
		}
	}
	if path := os.Getenv("HMC_PORTRAIT_PREVIEW"); path != "" {
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, window.Canvas().Capture()); err != nil {
			t.Fatal(err)
		}
	}
	d.deviceMenu()
	if d.settings.popup.Size() != window.Canvas().Size() {
		t.Fatal("portrait settings do not fill screen")
	}
	d.settings.close()
}

// Model the mobile canvas contract: Canvas.Size is the full screen, while
// overlays are positioned and sized within InteractiveArea by the iOS driver.
type insetTestCanvas struct {
	fyne.Canvas
	left, top, right, bottom float32
}

func (c *insetTestCanvas) InteractiveArea() (fyne.Position, fyne.Size) {
	return fyne.NewPos(c.left, c.top), c.Canvas.Size().SubtractWidthHeight(c.left+c.right, c.top+c.bottom)
}

type insetTestWindow struct {
	fyne.Window
	canvas fyne.Canvas
}

func (w *insetTestWindow) Canvas() fyne.Canvas { return w.canvas }

func TestSettingsRespectSmallPhoneSafeAreas(t *testing.T) {
	previous := i18n.Language()
	defer i18n.SetLocale(previous)
	i18n.SetLocale("de")
	for _, tc := range []struct {
		name                                    string
		width, height, left, top, right, bottom float32
	}{
		{"small-portrait", 320, 568, 0, 20, 0, 0},
		{"small-landscape", 568, 320, 0, 0, 0, 0},
		{"notch-portrait", 393, 852, 0, 59, 0, 34},
		{"notch-landscape-right", 852, 393, 0, 0, 59, 21},
		{"notch-landscape-left", 852, 393, 59, 0, 0, 21},
	} {
		t.Run(tc.name, func(t *testing.T) {
			application := test.NewApp()
			defer application.Quit()
			application.Settings().SetTheme(meterTheme{})
			window := test.NewWindow(nil)
			defer window.Close()
			window.SetPadded(false)
			window.Resize(fyne.NewSize(tc.width, tc.height))
			if window.Canvas().Size() != fyne.NewSize(tc.width, tc.height) {
				t.Fatal("test viewport differs from device size")
			}
			canvas := &insetTestCanvas{Canvas: window.Canvas(), left: tc.left, top: tc.top, right: tc.right, bottom: tc.bottom}
			wrapped := &insetTestWindow{Window: window, canvas: canvas}
			d := newDashboardForLayout(application, wrapped, true)
			window.SetContent(d.root)
			d.setDisplayConfig(display.DisplayConfig{Mode: display.LayoutThree, Meas: display.MeasLimits})
			d.deviceMenu()
			s := d.settings
			position, area := canvas.InteractiveArea()
			for _, overlay := range canvas.Overlays().List() {
				overlay.Resize(area)
				overlay.Move(position)
			}
			if s.popup.Size() != area {
				t.Fatalf("overlay exceeds safe area: %v vs %v", s.popup.Size(), area)
			}
			for index := range s.tabs.Items {
				test.Tap(s.tabs.cards[index])
				if s.tabs.SelectedIndex() != index {
					t.Fatal("touch navigation did not select section")
				}
				for _, card := range s.tabs.cards {
					if card.Size().Height < 44 || card.Size().Width < 90 {
						t.Fatalf("main section touch target too small: %v", card.Size())
					}
				}
				for _, button := range []*widget.Button{s.ok, s.cancel, s.reset} {
					if button.Size().Height < 48 {
						t.Fatalf("footer touch target too short: %v", button.Size())
					}
					point := application.Driver().AbsolutePositionForObject(button)
					if point.X < position.X || point.Y < position.Y || point.X+button.Size().Width > position.X+area.Width+1 || point.Y+button.Size().Height > position.Y+area.Height+1 {
						t.Fatalf("button %s outside safe area: %v + %v; area %v + %v", button.Text, point, button.Size(), position, area)
					}
				}
				if content := s.tabs.Items[index].Content.(*container.Scroll); content.Content.Size().Width > content.Size().Width+1 {
					t.Fatalf("section %d overflows horizontally: content %v viewport %v", index, content.Content.Size(), content.Size())
				}
				if index == 1 {
					for _, source := range display.MeasSources {
						s.source.SetSelected(source.Label())
						content := s.tabs.Items[index].Content.(*container.Scroll)
						if content.Content.Size().Width > content.Size().Width+1 {
							t.Fatalf("MEAS %s exceeds viewport: %v vs %v", source, content.Content.Size(), content.Size())
						}
					}
				}
			}
			s.layout.SetSelected("Auto")
			test.Tap(s.tabs.cards[1])
			if s.tabs.SelectedIndex() == 1 || !s.tabs.cards[1].Disabled() {
				t.Fatal("disabled MEAS touch target selectable")
			}
			s.layout.SetSelected("Man 3")
			test.Tap(s.tabs.cards[1])
			if s.tabs.SelectedIndex() != 1 {
				t.Fatal("MEAS touch target did not enable")
			}
			if prefix := os.Getenv("HMC_SAFE_SETTINGS_PREVIEW"); prefix != "" {
				s.tabs.SelectIndex(0)
				f, err := os.Create(prefix + "-" + tc.name + ".png")
				if err != nil {
					t.Fatal(err)
				}
				err = png.Encode(f, window.Canvas().Capture())
				f.Close()
				if err != nil {
					t.Fatal(err)
				}
			}
			// Rotate with the dialog still open and update the simulated iOS insets.
			canvas.left, canvas.top, canvas.right, canvas.bottom = 0, 0, 0, 0
			notch := tc.top >= 59 || tc.left > 0 || tc.right > 0
			if notch {
				if tc.width > tc.height {
					canvas.top = 59
					canvas.bottom = 34
				} else {
					canvas.left = 59
					canvas.right = 59
					canvas.bottom = 21
				}
			}
			window.Resize(fyne.NewSize(tc.height, tc.width))
			position, area = canvas.InteractiveArea()
			for _, overlay := range canvas.Overlays().List() {
				overlay.Resize(area)
				overlay.Move(position)
			}
			if s.popup.Size() != area {
				t.Fatal("overlay did not follow rotated safe area")
			}
			for _, button := range []*widget.Button{s.ok, s.cancel, s.reset} {
				point := application.Driver().AbsolutePositionForObject(button)
				if point.X < position.X || point.Y < position.Y || point.X+button.Size().Width > position.X+area.Width+1 || point.Y+button.Size().Height > position.Y+area.Height+1 {
					t.Fatalf("button %s clipped after rotation", button.Text)
				}
			}
			test.Tap(s.cancel)
			if d.settings != nil {
				t.Fatal("Cancel unreachable")
			}
		})
	}
}

func TestPortraitUnknownUnitAndStatisticsUseCardHeaders(t *testing.T) {
	application := test.NewApp()
	defer application.Quit()
	window := test.NewWindow(nil)
	defer window.Close()
	window.Resize(fyne.NewSize(320, 568))
	d := newDashboardForLayout(application, window, true)
	window.SetContent(d.root)
	config := display.DisplayConfig{Mode: display.LayoutThree, Meas: display.MeasStatistics}
	d.setDisplayConfig(config)
	var calculation display.LocalMeas
	state := meter.State{Function: "VOLT", Range: 40, ADC: "SLOW"}
	stats := calculation.Evaluate(display.RawReading{Primary: 6, State: state}, config)
	d.apply(display.Snapshot{Connected: true, MeasSource: display.MeasStatistics, Fields: []display.Field{
		display.MainField(6, state), display.SecondField(.012345, display.SecondaryMeaning{}), stats,
	}})
	second := test.WidgetRenderer(d.rows[1]).(*readoutRenderer)
	if !second.unit.Visible() || second.unit.Size().Height < 44 || second.matrix.Position().Y < second.unit.Position().Y+second.unit.Size().Height {
		t.Fatal("unknown-unit header is too small or overlaps number")
	}
	third := test.WidgetRenderer(d.rows[2]).(*readoutRenderer)
	if !d.rows[2].portrait || third.matrix.Visible() {
		t.Fatal("statistics not rendered as portrait cells")
	}
	for i, cell := range third.cells {
		if !cell.Visible() || cell.Position().X+cell.Size().Width > d.rows[2].Size().Width || cell.Position().Y+cell.Size().Height > d.rows[2].Size().Height {
			t.Fatalf("statistics cell %d outside card", i)
		}
	}
}
