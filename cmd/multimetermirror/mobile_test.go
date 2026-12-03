package main

import (
	"image/png"
	"os"
	"testing"

	"fyne.io/fyne/v2"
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
			d := newDashboard(application, window)
			window.SetContent(d.root)
			window.Resize(fyne.NewSize(844, 390))
			d.apply(display.Snapshot{Connected: true, MeasSource: display.MeasPower, Fields: []display.Field{display.MainField(6, meter.State{Function: "VOLT"}), display.PowerField(.12)}})
			d.deviceMenu()
			var layoutSelect, measSelect *widget.Select
			visited := map[fyne.CanvasObject]bool{}
			var walk func(fyne.CanvasObject)
			walk = func(object fyne.CanvasObject) {
				if object == nil || visited[object] {
					return
				}
				visited[object] = true
				if control, ok := object.(*widget.Select); ok {
					for _, option := range control.Options {
						if option == "Man 3" {
							layoutSelect = control
						}
						if option == display.MeasStatistics.Label() {
							measSelect = control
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
			if layoutSelect == nil || measSelect == nil || !measSelect.Disabled() {
				t.Fatal("layout settings missing or MEAS not disabled in Auto")
			}
			layoutSelect.SetSelected("Man 3")
			if measSelect.Disabled() || d.status.Text != "Man 3" || !d.rows[1].Visible() || !d.rows[2].Visible() || d.rows[1].field.Number != "-" {
				t.Fatal("manual three-row layout incorrect")
			}
			measSelect.SetSelected(display.MeasStatistics.Label())
			if d.rows[2].field.Number != "-" || d.rows[2].field.Label != display.MeasStatistics.Label() {
				t.Fatal("previous power relabeled as mean")
			}
			secondWindow := test.NewWindow(nil)
			defer secondWindow.Close()
			restored := newDashboard(application, secondWindow)
			if config := restored.engine.DisplayConfig(); config.Mode != display.LayoutThree || config.Meas != display.MeasStatistics {
				t.Fatalf("preferences not restored: %+v", config)
			}
			layoutSelect.SetSelected("Man 1")
			if d.rows[1].Visible() || d.rows[2].Visible() || d.status.Text != "Man 1" {
				t.Fatal("one-row override ignored")
			}
			layoutSelect.SetSelected("Auto")
			if d.status.Text != "Auto" || d.rows[1].Visible() || !d.rows[2].Visible() || d.rows[2].field.Number == "-" {
				t.Fatal("automatic layout not restored")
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
			var apply *widget.Button
			var unit *widget.Select
			visited := map[fyne.CanvasObject]bool{}
			var walk func(fyne.CanvasObject)
			walk = func(object fyne.CanvasObject) {
				if object == nil || visited[object] {
					return
				}
				visited[object] = true
				if button, ok := object.(*widget.Button); ok && button.Text == i18n.T("Apply") {
					apply = button
				}
				if selectBox, ok := object.(*widget.Select); ok {
					for _, option := range selectBox.Options {
						if option == "V" {
							unit = selectBox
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
			if apply == nil {
				t.Fatal("MEAS parameter dialog missing")
			}
			if path := os.Getenv("HMC_MEAS_PREVIEW"); path != "" && source == display.MeasDB {
				f, err := os.Create(path)
				if err != nil {
					t.Fatal(err)
				}
				err = png.Encode(f, window.Canvas().Capture())
				f.Close()
				if err != nil {
					t.Fatal(err)
				}
			}
			if unit != nil {
				unit.SetSelected("V")
			}
			test.Tap(apply)
			if len(window.Canvas().Overlays().List()) != 0 {
				t.Fatal("parameter dialog did not apply")
			}
			saved := loadMeasOptions(application.Preferences().String("measOptions"))
			if saved != d.engine.DisplayConfig().Options {
				t.Fatal("MEAS parameters not persisted")
			}
			if unit != nil && saved.ParamUnit != "V" {
				t.Fatal("base unit not applied")
			}
		})
	}
}

func TestBackgroundDisconnectDefaultsOffAndPersists(t *testing.T) {
	application := test.NewApp()
	defer application.Quit()
	window := test.NewWindow(nil)
	defer window.Close()
	d := newDashboard(application, window)
	panel := d.backgroundDisconnectSetting().(*fyne.Container)
	check := panel.Objects[0].(*widget.Check)
	if check.Checked {
		t.Fatal("background disconnect must default off on iOS")
	}
	test.Tap(check)
	if !application.Preferences().Bool("disconnectInBackground") {
		t.Fatal("enabled preference not saved")
	}
	reopened := d.backgroundDisconnectSetting().(*fyne.Container).Objects[0].(*widget.Check)
	if !reopened.Checked {
		t.Fatal("saved preference not restored")
	}
	test.Tap(reopened)
	if application.Preferences().Bool("disconnectInBackground") {
		t.Fatal("disabled preference not saved")
	}
}
