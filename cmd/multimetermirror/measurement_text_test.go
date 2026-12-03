package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"github.com/tseiman/Multimeter-Mirror/internal/display"
)

func TestSimpleFontSkipsDotMatrixRenderer(t *testing.T) {
	application := test.NewApp()
	defer application.Quit()
	window := test.NewWindow(nil)
	defer window.Close()
	window.Resize(fyne.NewSize(600, 120))
	value := newMeasurementText("6.0023", inks[0])
	window.SetContent(value)
	value.Set("6.0023", inks[0], true)
	renderer := test.WidgetRenderer(value).(*measurementTextRenderer)
	if renderer.matrix.Visible() || !renderer.text.Visible() || !renderer.text.TextStyle.Monospace {
		t.Fatal("simple mode did not select monospace text")
	}
	calls := 0
	renderer.matrix.Generator = func(w, h int) image.Image { calls++; return image.NewRGBA(image.Rect(0, 0, w, h)) }
	window.Canvas().Capture()
	if calls != 0 {
		t.Fatal("plain mode rendered dot matrix")
	}
	value.Set("-6.0023", inks[0], true)
	if renderer.text.Text != "-6.0023" {
		t.Fatal("negative reading lost")
	}
	value.Set("6.0023", inks[0], true)
	if renderer.text.Text != " 6.0023" {
		t.Fatal("positive sign column not reserved")
	}
	value.Set("6.0023", inks[0], false)
	if !renderer.matrix.Visible() || renderer.text.Visible() {
		t.Fatal("dot matrix not restored")
	}
}

func TestSimpleFontPreferenceAndAllReadingRows(t *testing.T) {
	application := test.NewApp()
	defer application.Quit()
	application.Settings().SetTheme(meterTheme{})
	window := test.NewWindow(nil)
	defer window.Close()
	window.Resize(fyne.NewSize(844, 390))
	d := newDashboard(application, window)
	window.SetContent(d.root)
	d.setDisplayConfig(display.DisplayConfig{Mode: display.LayoutThree, Meas: display.MeasStatistics})
	field := display.Field{Role: display.Power, Label: "Statistics", Grid: true, Local: true}
	for i := range field.Cells {
		field.Cells[i] = display.Cell{Label: "Mean", Number: "12.345", Unit: "mV"}
	}
	snapshot := display.Snapshot{Connected: true, MeasSource: display.MeasStatistics, Fields: []display.Field{
		{Role: display.Main, Label: "Voltage", Number: "6.0023", Unit: "V DC"},
		{Role: display.Secondary, Label: "Current", Number: "12.345", Unit: "mA DC"}, field,
	}}
	d.apply(snapshot)
	d.deviceMenu()
	settings := d.settings
	settings.plainFont.SetChecked(true)
	test.Tap(settings.cancel)
	if d.engine.DisplayConfig().PlainFont {
		t.Fatal("Cancel saved font preference")
	}
	d.deviceMenu()
	settings = d.settings
	settings.plainFont.SetChecked(true)
	test.Tap(settings.ok)
	if !application.Preferences().Bool("plainFont") {
		t.Fatal("font preference not saved")
	}
	for _, row := range d.rows {
		renderer := test.WidgetRenderer(row).(*readoutRenderer)
		if !row.plainFont || !renderer.matrix.plain {
			t.Fatal("reading did not switch font")
		}
		if row.field.Grid {
			for _, cell := range renderer.cells {
				if !cell.plain {
					t.Fatal("statistics font not changed")
				}
			}
		}
	}
	otherWindow := test.NewWindow(nil)
	defer otherWindow.Close()
	if !newDashboard(application, otherWindow).engine.DisplayConfig().PlainFont {
		t.Fatal("font preference not restored")
	}
	if path := os.Getenv("HMC_SIMPLE_FONT_PREVIEW"); path != "" {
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
	settings = d.settings
	test.Tap(settings.reset)
	test.Tap(settings.ok)
	if d.engine.DisplayConfig().PlainFont {
		t.Fatal("defaults did not restore dot matrix")
	}
}

func BenchmarkMeasurementRendering(b *testing.B) {
	for _, plain := range []bool{false, true} {
		name := "matrix"
		if plain {
			name = "simple"
		}
		b.Run(name, func(b *testing.B) {
			application := test.NewApp()
			defer application.Quit()
			window := test.NewWindow(nil)
			defer window.Close()
			window.Resize(fyne.NewSize(1170, 300))
			value := newMeasurementText("6.0023", color.NRGBA{139, 255, 209, 255})
			window.SetContent(value)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				text := "6.0023"
				if i%2 == 0 {
					text = "6.0024"
				}
				value.Set(text, inks[0], plain)
				window.Canvas().Capture()
			}
		})
	}
}
