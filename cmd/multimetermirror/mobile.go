package main

import (
	"context"
	"flag"
	"fmt"
	"image/color"
	"log"
	"runtime"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/tseiman/Multimeter-Mirror/internal/display"
	"github.com/tseiman/Multimeter-Mirror/internal/meter"
)

const appVersion = "0.3.7"
const appName = "Multimeter Mirror"

// Reverse-domain identity shared by Fyne preferences and Apple bundles.
const appID = "de.mdnetwork.ts.multimetermirror"

type meterTheme struct{}

func (meterTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNamePrimary:
		return color.NRGBA{139, 255, 209, 255}
	case theme.ColorNameForegroundOnPrimary:
		return color.NRGBA{8, 23, 26, 255}
	case theme.ColorNameBackground:
		return color.NRGBA{5, 12, 16, 255}
	case theme.ColorNameButton:
		return color.NRGBA{25, 42, 47, 255}
	case theme.ColorNameInputBackground:
		return color.NRGBA{15, 28, 34, 255}
	}
	return theme.DefaultTheme().Color(name, theme.VariantDark)
}
func (meterTheme) Font(style fyne.TextStyle) fyne.Resource    { return theme.DefaultTheme().Font(style) }
func (meterTheme) Icon(name fyne.ThemeIconName) fyne.Resource { return theme.DefaultTheme().Icon(name) }
func (meterTheme) Size(name fyne.ThemeSizeName) float32       { return theme.DefaultTheme().Size(name) }

type dashboard struct {
	root           fyne.CanvasObject
	engine         *display.Engine
	rows           [3]*readout
	status, footer *widget.Label
	latest         display.Snapshot
	window         fyne.Window
	app            fyne.App
	active         bool
	cancelSearch   context.CancelFunc
	cancelCapture  context.CancelFunc
	rangeBar       *rangeBar
	captureButton  *widget.Button
	capturing      bool
}

func newDashboard(application fyne.App, window fyne.Window) *dashboard {
	d := &dashboard{app: application, window: window, status: widget.NewLabel("Getrennt"), footer: widget.NewLabel("Nur Anzeige · keine Geräteeinstellungen")}
	d.rangeBar = newRangeBar()
	d.rangeBar.Hide()
	d.rows[0] = newReadout(display.Main, nil)
	d.rows[1] = newReadout(display.Secondary, d.unitMenu)
	d.rows[1].Hide()
	d.rows[2] = newReadout(display.Power, nil)
	d.rows[2].Hide()
	d.engine = display.NewEngine(func(s display.Snapshot) {
		fyne.Do(func() {
			if d.engine.Current(s) {
				d.apply(s)
			}
		})
	})
	title := canvas.NewText(appName, color.NRGBA{139, 255, 209, 255})
	title.TextSize = 20
	title.TextStyle.Bold = true
	connect := widget.NewButtonWithIcon("", theme.SettingsIcon(), d.deviceMenu)
	d.captureButton = widget.NewButtonWithIcon("Bild", theme.DocumentSaveIcon(), d.captureScreenshot)
	d.captureButton.Disable()
	full := widget.NewButtonWithIcon("", theme.ViewFullScreenIcon(), func() { window.SetFullScreen(!window.FullScreen()) })
	window.Canvas().SetOnTypedKey(func(event *fyne.KeyEvent) {
		if event.Name == fyne.KeyEscape && window.FullScreen() {
			window.SetFullScreen(false)
		}
	})
	if application.Driver().Device().IsMobile() {
		full.Hide()
	}
	header := container.NewBorder(nil, nil, title, container.NewHBox(d.status, d.captureButton, connect, full), layout.NewSpacer())
	rows := container.New(rowsLayout{}, d.rows[0], d.rangeBar, d.rows[1], d.rows[2])
	d.footer.TextStyle = fyne.TextStyle{Italic: true}
	d.root = container.NewPadded(container.NewBorder(header, d.footer, nil, nil, rows))
	d.setRangeVisible(application.Preferences().Bool("showRange"))
	d.apply(display.Snapshot{Status: "Getrennt"})
	return d
}
func (d *dashboard) setRangeVisible(show bool) {
	if show {
		d.rangeBar.Show()
	} else {
		d.rangeBar.Hide()
	}
	d.engine.SetRangeVisible(show)
	d.app.Preferences().SetBool("showRange", show)
	if d.root != nil {
		d.root.Refresh()
	}
}
func (d *dashboard) startSavedConnection() {
	host := d.app.Preferences().StringWithFallback("host", "R-HMC8012-00082.local")
	port := d.app.Preferences().StringWithFallback("port", "5025")
	d.engine.Start(host, port)
	d.active = true
}

func (d *dashboard) apply(s display.Snapshot) {
	d.latest = s
	d.rangeBar.Set(s.Range)
	if s.Connected && !s.Demo && !d.capturing {
		d.captureButton.Enable()
	} else {
		d.captureButton.Disable()
	}
	for _, row := range d.rows {
		row.Hide()
	}
	for _, field := range s.Fields {
		if int(field.Role) < len(d.rows) {
			d.rows[field.Role].Set(field)
			d.rows[field.Role].Show()
		}
	}
	if len(s.Fields) == 0 {
		d.rows[0].Set(display.Field{Role: display.Main, Label: "Messwert", Number: "-", Unit: ""})
		d.rows[0].Show()
	}
	d.status.SetText(s.Status)
	if s.Demo {
		d.status.SetText("DEMO")
	}
	footer := "Nur Anzeige · keine Geräteeinstellungen"
	if s.Connected {
		footer = fmt.Sprintf("Live · %.0f Abfragen/s", s.Rate)

	}
	if s.Demo {
		footer = "Lokale Demo · keine Geräteverbindung"
		if s.SecondaryAvailable && !s.Meaning.Valid() {
			footer += " · ? antippen"
		}
	}
	if s.Error != "" {
		footer = s.Error
	}
	d.footer.SetText(footer + " · v" + appVersion)
	d.root.Refresh()
}
func (d *dashboard) stop() {
	if d.cancelCapture != nil {
		d.cancelCapture()
	}
	d.engine.Stop()
	d.active = false
	d.apply(display.Snapshot{Status: "Getrennt"})
}

func (d *dashboard) captureScreenshot() {
	if !d.latest.Connected || d.latest.Demo || d.capturing {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	d.cancelCapture = cancel
	d.capturing = true
	d.captureButton.Disable()
	d.captureButton.SetText("…")
	go func() {
		path, err := d.engine.CaptureScreenshot(ctx, "")
		cancel()
		fyne.Do(func() {
			d.capturing = false
			d.captureButton.SetText("Bild")
			if d.latest.Connected && !d.latest.Demo {
				d.captureButton.Enable()
			}
			if err != nil {
				dialog.ShowInformation("Gerätebild · v"+appVersion, err.Error(), d.window)
				return
			}
			message := path
			if runtime.GOOS == "ios" {
				message = "Gespeichert unter Dateien → Auf meinem iPhone/iPad → Multimeter Mirror → HMC8012 Screenshots."
			}
			dialog.ShowInformation("Gerätebild gespeichert", message, d.window)
		})
	}()
}

func (d *dashboard) unitMenu() {
	if !d.latest.SecondaryAvailable {
		return
	}
	selected := d.engine.Meaning()
	prefix := widget.NewSelect([]string{"keiner", "p", "n", "µ", "m", "k", "M", "G"}, nil)
	prefix.SetSelected("keiner")
	if selected.Prefix != "" {
		prefix.SetSelected(selected.Prefix)
	}
	signal := widget.NewSelect([]string{"ohne", "DC", "AC", "AC+DC"}, nil)
	signal.SetSelected("ohne")
	if selected.Signal != "" {
		signal.SetSelected(selected.Signal)
	}
	var popup *dialog.CustomDialog
	var buttons []*widget.Button
	save := widget.NewButton("Übernehmen", func() {
		value := display.SecondaryMeaning{Unit: selected.Unit}
		if prefix.Selected != "keiner" {
			value.Prefix = prefix.Selected
		}
		if signal.Selected != "ohne" {
			value.Signal = signal.Selected
		}
		if err := d.engine.SetMeaning(value); err != nil {
			dialog.ShowInformation("Einheit", err.Error(), d.window)
			return
		}
		popup.Hide()
	})
	save.Importance = widget.HighImportance
	if !selected.Valid() {
		save.Disable()
	}
	grid := container.NewGridWithColumns(6)
	for _, unit := range display.Units {
		value := unit
		button := widget.NewButton(unit, nil)
		button.OnTapped = func() {
			selected.Unit = value
			for _, b := range buttons {
				b.Importance = widget.MediumImportance
				if b.Text == value {
					b.Importance = widget.HighImportance
				}
				b.Refresh()
			}
			if value == "V" || value == "A" {
				signal.Enable()
			} else {
				signal.SetSelected("ohne")
				signal.Disable()
			}
			if value == "dB" || value == "dBm" || value == "°C" || value == "K" || value == "°F" {
				prefix.SetSelected("keiner")
				prefix.Disable()
			} else {
				prefix.Enable()
			}
			save.Enable()
		}
		if selected.Unit == value {
			button.Importance = widget.HighImportance
		}
		buttons = append(buttons, button)
		grid.Add(button)
	}
	if selected.Unit != "V" && selected.Unit != "A" {
		signal.SetSelected("ohne")
		signal.Disable()
	}
	hint := widget.NewLabel("Nur Zuordnung in der App. Bei einer Änderung der Zweitfunktion bitte erneut prüfen.")
	hint.Wrapping = fyne.TextWrapWord
	fields := container.NewGridWithColumns(2, widget.NewForm(widget.NewFormItem("Vorsatz", prefix)), widget.NewForm(widget.NewFormItem("Signal", signal)))
	content := container.NewVBox(grid, fields, hint)
	popup = dialog.NewCustomWithoutButtons("Zweitwert · Einheit wählen", content, d.window)
	cancel := widget.NewButton("Abbrechen", func() { popup.Hide() })
	clear := widget.NewButton("Zurück auf ?", func() { _ = d.engine.SetMeaning(display.SecondaryMeaning{}); popup.Hide() })
	popup.SetButtons([]fyne.CanvasObject{clear, cancel, save})
	popup.Resize(fyne.NewSize(min(650, d.window.Canvas().Size().Width-32), min(310, d.window.Canvas().Size().Height-24)))
	popup.Show()
}

func (d *dashboard) deviceMenu() {
	host := widget.NewEntry()
	host.SetText(d.app.Preferences().StringWithFallback("host", "R-HMC8012-00082.local"))
	host.SetPlaceHolder("Hostname oder IP-Adresse")
	port := widget.NewEntry()
	port.SetText(d.app.Preferences().StringWithFallback("port", "5025"))
	info := widget.NewLabel("")
	info.Wrapping = fyne.TextWrapWord
	if d.latest.Identity != "" {
		info.SetText(d.latest.Identity)
	}
	choices := widget.NewSelect([]string{}, nil)
	choices.PlaceHolder = "Gefundene Geräte"
	choices.Hide()
	var found []meter.Device
	choices.OnChanged = func(name string) {
		for _, device := range found {
			if name == device.Name {
				host.SetText(device.Address)
			}
		}
	}
	var popup *dialog.CustomDialog
	connect := widget.NewButton("Verbinden", func() {
		address := strings.TrimSpace(host.Text)
		number, err := strconv.Atoi(port.Text)
		if address == "" || strings.Contains(address, "/") || err != nil || number < 1 || number > 65535 {
			info.SetText("Bitte eine Geräteadresse und einen gültigen Port eingeben.")
			return
		}
		d.app.Preferences().SetString("host", address)
		d.app.Preferences().SetString("port", port.Text)
		if d.cancelCapture != nil {
			d.cancelCapture()
		}
		d.engine.Start(address, port.Text)
		d.active = true
		popup.Hide()
	})
	connect.Importance = widget.HighImportance
	search := widget.NewButtonWithIcon("Geräte suchen", theme.SearchIcon(), nil)
	search.OnTapped = func() {
		if d.cancelSearch != nil {
			d.cancelSearch()
		}
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		d.cancelSearch = cancel
		search.Disable()
		info.SetText("Suche im lokalen Netzwerk …")
		go func() {
			devices, err := meter.Discover(ctx)
			fyne.Do(func() {
				search.Enable()
				if err != nil {
					info.SetText(err.Error())
					return
				}
				found = devices
				names := make([]string, 0, len(devices))
				for _, device := range devices {
					names = append(names, device.Name)
				}
				choices.Options = names
				choices.Refresh()
				choices.Show()
				info.SetText(fmt.Sprintf("%d Gerät(e) gefunden", len(devices)))
			})
		}()
	}
	form := widget.NewForm(widget.NewFormItem("Gerät", host), widget.NewFormItem("Port", port))
	rangeCheck := widget.NewCheck("Bereichsbalken beim Hauptwert anzeigen", d.setRangeVisible)
	rangeCheck.SetChecked(d.rangeBar.Visible())
	demoButton := widget.NewButton("Demo", func() { popup.Hide(); d.demoMenu() })
	popup = dialog.NewCustomWithoutButtons("Einstellungen", container.NewVScroll(container.NewVBox(rangeCheck, form, search, choices, info, demoButton)), d.window)
	disconnect := widget.NewButton("Trennen", func() { d.stop(); popup.Hide() })
	closeButton := widget.NewButton("Schließen", func() { popup.Hide() })
	popup.SetButtons([]fyne.CanvasObject{disconnect, closeButton, connect})
	popup.SetOnClosed(func() {
		if d.cancelSearch != nil {
			d.cancelSearch()
		}
	})
	popup.Resize(fyne.NewSize(min(650, d.window.Canvas().Size().Width-32), min(310, d.window.Canvas().Size().Height-24)))
	popup.Show()
}
func (d *dashboard) demoMenu() {
	mode := widget.NewSelect([]string{"Leistung", "Zweitwert", "Spannung", "Strom", "Diode", "Durchgang"}, nil)
	mode.SetSelected("Leistung")
	dialog.NewCustomConfirm("Lokale Demo", "Starten", "Abbrechen", container.NewVBox(widget.NewLabel("Keine Verbindung zum Messgerät."), mode), func(ok bool) {
		if ok {
			if d.cancelCapture != nil {
				d.cancelCapture()
			}
			d.engine.SetDemoMode(mode.Selected)
			d.engine.Demo()
			d.active = true
		}
	}, d.window).Show()
}
func main() {
	demo := flag.Bool("demo", false, "Local demo, no device connection")
	flag.Parse()
	log.Print(appName + " v" + appVersion + ": starting UI")
	app.SetMetadata(fyne.AppMetadata{ID: appID, Name: appName, Version: appVersion, Build: 10})
	application := app.NewWithID(appID)
	application.Settings().SetTheme(meterTheme{})
	window := application.NewWindow(appName + " · v" + appVersion)
	window.Resize(fyne.NewSize(1000, 430))
	d := newDashboard(application, window)
	window.SetContent(d.root)
	window.SetOnClosed(func() {
		d.engine.Stop()
		if d.cancelCapture != nil {
			d.cancelCapture()
		}
		if d.cancelSearch != nil {
			d.cancelSearch()
		}
	})
	if *demo {
		d.engine.Demo()
		d.active = true
	}
	if !*demo {
		d.startSavedConnection()
	}
	log.Print(appName + ": entering UI event loop")
	window.ShowAndRun()
}
