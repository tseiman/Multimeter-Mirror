package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"image/color"
	"log"
	"runtime"
	"sync/atomic"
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
	"github.com/tseiman/Multimeter-Mirror/internal/i18n"
)

const appVersion = "0.3.29"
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
	root            fyne.CanvasObject
	engine          *display.Engine
	rows            [3]*readout
	status, footer  *widget.Label
	latest          display.Snapshot
	window          fyne.Window
	app             fyne.App
	active          bool
	cancelSearch    context.CancelFunc
	cancelCapture   context.CancelFunc
	rangeBar        *rangeBar
	captureButton   *widget.Button
	capturing       bool
	settings        *settingsPanel
	mobileLayout    bool
	landscapeStatus *canvas.Text
	mobileHeader    *fyne.Container
}

func newDashboard(application fyne.App, window fyne.Window) *dashboard {
	return newDashboardForLayout(application, window, runtime.GOOS == "ios")
}

func newDashboardForLayout(application fyne.App, window fyne.Window, mobile bool) *dashboard {
	d := &dashboard{app: application, window: window, status: widget.NewLabel(i18n.T("Disconnected")), footer: widget.NewLabel(i18n.T("Read-only display · no instrument settings"))}
	d.mobileLayout = mobile
	d.rangeBar = newRangeBar()
	d.rangeBar.mobileLayout = mobile
	d.rangeBar.Hide()
	d.rows[0] = newReadout(display.Main, nil)
	d.rows[1] = newReadout(display.Secondary, d.unitMenu)
	d.rows[1].Hide()
	d.rows[2] = newReadout(display.Power, d.measMenu)
	d.rows[2].Hide()
	for _, row := range d.rows {
		row.mobileLayout = mobile
	}
	updates := newSnapshotQueue(fyne.Do, func(s display.Snapshot) {
		if d.engine.Current(s) {
			d.apply(s)
		}
	})
	d.engine = display.NewEngine(updates.submit)
	title := canvas.NewText(appName, color.NRGBA{139, 255, 209, 255})
	title.TextSize = 20
	title.TextStyle.Bold = true
	connect := widget.NewButtonWithIcon("", theme.SettingsIcon(), d.deviceMenu)
	d.captureButton = widget.NewButtonWithIcon(i18n.T("Image"), theme.DocumentSaveIcon(), d.captureScreenshot)
	d.captureButton.Disable()
	full := widget.NewButtonWithIcon("", theme.ViewFullScreenIcon(), func() { window.SetFullScreen(!window.FullScreen()) })
	window.Canvas().SetOnTypedKey(func(event *fyne.KeyEvent) {
		if event.Name == fyne.KeyEscape {
			if d.settings != nil {
				d.settings.close()
			} else if window.FullScreen() {
				window.SetFullScreen(false)
			}
		}
	})
	if mobile || application.Driver().Device().IsMobile() {
		full.Hide()
	}
	header := container.NewBorder(nil, nil, title, container.NewHBox(d.status, d.captureButton, connect, full), layout.NewSpacer())
	var mobileHeader *mobileHeaderLayout
	if mobile {
		d.landscapeStatus = canvas.NewText("", color.NRGBA{154, 176, 184, 255})
		d.landscapeStatus.Alignment = fyne.TextAlignCenter
		d.landscapeStatus.TextStyle.Italic = true
		d.landscapeStatus.TextSize = 11
		mobileHeader = &mobileHeaderLayout{title: title, status: d.landscapeStatus}
		header = container.New(mobileHeader, title, container.NewHBox(d.status, d.captureButton, connect), d.landscapeStatus)
		d.mobileHeader = header
	}
	rows := container.New(rowsLayout{mobile: mobile}, d.rows[0], d.rangeBar, d.rows[1], d.rows[2])
	d.footer.TextStyle = fyne.TextStyle{Italic: true}
	if mobile {
		d.footer.Truncation = fyne.TextTruncateEllipsis
		d.root = container.NewPadded(container.New(mobileDashboardLayout{header: mobileHeader}, header, d.footer, rows))
	} else {
		d.root = container.NewPadded(container.NewBorder(header, d.footer, nil, nil, rows))
	}
	d.engine.SetDisplayConfig(display.DisplayConfig{Mode: display.LayoutMode(application.Preferences().Int("layoutMode")), PlainFont: application.Preferences().Bool("plainFont"), FormatByRange: application.Preferences().BoolWithFallback("formatByRange", true), Meas: display.MeasSource(application.Preferences().StringWithFallback("measSource", string(display.MeasPower))), Options: loadMeasOptions(application.Preferences().String("measOptions"))})
	d.setRangeVisible(application.Preferences().Bool("showRange"))
	d.apply(display.Snapshot{Status: i18n.T("Disconnected")})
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
func (d *dashboard) setDisplayConfig(config display.DisplayConfig) {
	config = config.Normalized()
	d.engine.SetDisplayConfig(config)
	d.app.Preferences().SetInt("layoutMode", int(config.Mode))
	d.app.Preferences().SetString("measSource", string(config.Meas))
	d.app.Preferences().SetBool("formatByRange", config.FormatByRange)
	d.app.Preferences().SetBool("plainFont", config.PlainFont)
	if data, err := json.Marshal(config.Options); err == nil {
		d.app.Preferences().SetString("measOptions", string(data))
	}
	d.apply(d.latest)
}

func (d *dashboard) startSavedConnection() {
	host := d.app.Preferences().StringWithFallback("host", "R-HMC8012-00082.local")
	port := d.app.Preferences().StringWithFallback("port", "5025")
	d.engine.Start(host, port)
	d.active = true
}

func (d *dashboard) apply(s display.Snapshot) {
	d.latest = s
	if d.settings != nil {
		info := s.Status + "\n" + s.Identity
		if d.settings.info.Text != info {
			d.settings.info.SetText(info)
		}
		// Continue polling and local math, but do not repaint a covered dashboard.
		return
	}
	d.rangeBar.Set(s.Range)
	if s.Connected && !s.Demo && !d.capturing {
		d.captureButton.Enable()
	} else {
		d.captureButton.Disable()
	}
	var visible [3]bool
	layoutChanged := false
	config := d.engine.DisplayConfig()
	for _, row := range d.rows {
		if row.plainFont != config.PlainFont {
			row.plainFont = config.PlainFont
			row.Refresh()
		}
	}
	rawFields := s.Fields
	if config.Mode == display.LayoutThree && s.MeasSource != config.Meas {
		rawFields = nil
		for _, field := range s.Fields {
			if field.Role != display.Power {
				rawFields = append(rawFields, field)
			}
		}
	}
	fields := display.LayoutFields(rawFields, config, s.Meaning)
	for _, field := range fields {
		if int(field.Role) < len(d.rows) {
			row := d.rows[field.Role]
			if row.field.Grid != field.Grid {
				layoutChanged = true
			}
			row.Set(field)
			visible[field.Role] = true
		}
	}
	if len(fields) == 0 {
		d.rows[0].Set(display.Field{Role: display.Main, Label: i18n.T("Reading"), Number: "-", Unit: ""})
		visible[0] = true
	}
	for index, row := range d.rows {
		if visible[index] != row.Visible() {
			layoutChanged = true
			if visible[index] {
				row.Show()
			} else {
				row.Hide()
			}
		}
	}
	if d.status.Text != config.Mode.Badge() {
		d.status.SetText(config.Mode.Badge())
		layoutChanged = true
	}
	footer := i18n.T("Read-only display · no instrument settings")
	if !s.Connected && s.Status != "" {
		footer = s.Status
	}
	if s.Connected {
		footer = fmt.Sprintf(i18n.T("Live · %.0f queries/s"), s.Rate)

	}
	if s.Demo {
		footer = i18n.T("Local demo · no instrument connection")
		if s.SecondaryAvailable && !s.Meaning.Valid() {
			footer += i18n.T(" · tap ?")
		}
	}
	if s.Error != "" {
		footer = s.Error
	}
	text := footer + " · v" + appVersion
	if d.footer.Text != text {
		d.footer.SetText(text)
		if d.landscapeStatus != nil {
			d.landscapeStatus.Text = text
			d.landscapeStatus.Refresh()
			d.mobileHeader.Refresh()
		}
	}
	if layoutChanged {
		d.root.Refresh()
	}
}

// shutdown is safe to repeat and performs no UI work during teardown.
func (d *dashboard) shutdown() {
	if d.cancelCapture != nil {
		d.cancelCapture()
	}
	if d.cancelSearch != nil {
		d.cancelSearch()
	}
	d.engine.Stop()
}

func (d *dashboard) stop() {
	if d.cancelCapture != nil {
		d.cancelCapture()
	}
	d.engine.Stop()
	d.active = false
	d.apply(display.Snapshot{Status: i18n.T("Disconnected")})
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
			d.captureButton.SetText(i18n.T("Image"))
			if d.latest.Connected && !d.latest.Demo {
				d.captureButton.Enable()
			}
			if err != nil {
				dialog.ShowInformation(i18n.T("Instrument image · v")+appVersion, err.Error(), d.window)
				return
			}
			message := path
			if runtime.GOOS == "ios" {
				message = i18n.T("Saved in Files → On My iPhone/iPad → Multimeter Mirror → HMC8012 Screenshots.")
			}
			dialog.ShowInformation(i18n.T("Instrument image saved"), message, d.window)
		})
	}()
}

func (d *dashboard) unitMenu() {
	if !d.latest.SecondaryAvailable && d.engine.DisplayConfig().Mode < display.LayoutTwo {
		return
	}
	selected := d.engine.Meaning()
	prefix := widget.NewSelect([]string{i18n.T("no prefix"), "p", "n", "µ", "m", "k", "M", "G"}, nil)
	prefix.SetSelected(i18n.T("no prefix"))
	if selected.Prefix != "" {
		prefix.SetSelected(selected.Prefix)
	}
	signal := widget.NewSelect([]string{i18n.T("none"), "DC", "AC", "AC+DC"}, nil)
	signal.SetSelected(i18n.T("none"))
	if selected.Signal != "" {
		signal.SetSelected(selected.Signal)
	}
	var popup *dialog.CustomDialog
	var buttons []*widget.Button
	save := widget.NewButton(i18n.T("Apply"), func() {
		value := display.SecondaryMeaning{Unit: selected.Unit}
		if prefix.Selected != i18n.T("no prefix") {
			value.Prefix = prefix.Selected
		}
		if signal.Selected != i18n.T("none") {
			value.Signal = signal.Selected
		}
		if err := d.engine.SetMeaning(value); err != nil {
			dialog.ShowInformation(i18n.T("Unit"), err.Error(), d.window)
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
				signal.SetSelected(i18n.T("none"))
				signal.Disable()
			}
			if value == "dB" || value == "dBm" || value == "°C" || value == "K" || value == "°F" {
				prefix.SetSelected(i18n.T("no prefix"))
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
		signal.SetSelected(i18n.T("none"))
		signal.Disable()
	}
	hint := widget.NewLabel(i18n.T("App display assignment only. Recheck this selection after changing the secondary function."))
	hint.Wrapping = fyne.TextWrapWord
	fields := container.NewGridWithColumns(2, widget.NewForm(widget.NewFormItem(i18n.T("Prefix"), prefix)), widget.NewForm(widget.NewFormItem("Signal", signal)))
	content := container.NewVBox(grid, fields, hint)
	popup = dialog.NewCustomWithoutButtons(i18n.T("Secondary reading · choose unit"), content, d.window)
	cancel := widget.NewButton(i18n.T("Cancel"), func() { popup.Hide() })
	clear := widget.NewButton(i18n.T("Reset to ?"), func() { _ = d.engine.SetMeaning(display.SecondaryMeaning{}); popup.Hide() })
	popup.SetButtons([]fyne.CanvasObject{clear, cancel, save})
	_, safeSize := d.window.Canvas().InteractiveArea()
	popup.Resize(fyne.NewSize(min(650, safeSize.Width-24), min(310, safeSize.Height-24)))
	popup.Show()
}

func main() {
	demo := flag.Bool("demo", false, "Local demo, no device connection")
	flag.Parse()
	log.Print(appName + " v" + appVersion + ": starting UI")
	app.SetMetadata(fyne.AppMetadata{ID: appID, Name: appName, Version: appVersion, Build: 32})
	application := app.NewWithID(appID)
	application.Settings().SetTheme(meterTheme{})
	window := application.NewWindow(appName + " · v" + appVersion)
	window.Resize(fyne.NewSize(1000, 430))
	d := newDashboard(application, window)
	window.SetContent(d.root)
	// Close sockets before window teardown, and cover application-level Quit too.
	window.SetCloseIntercept(func() { d.shutdown(); window.SetCloseIntercept(nil); window.Close() })
	window.SetOnClosed(d.shutdown)
	application.Lifecycle().SetOnStopped(d.shutdown)
	defer d.shutdown()
	if runtime.GOOS == "ios" || runtime.GOOS == "android" {
		var background atomic.Bool
		application.Lifecycle().SetOnExitedForeground(func() {
			if runtime.GOOS != "ios" || d.app.Preferences().BoolWithFallback("disconnectInBackground", false) {
				background.Store(true)
				d.shutdown()
			}
		})
		application.Lifecycle().SetOnEnteredForeground(func() {
			if background.Swap(false) {
				fyne.Do(func() {
					if d.active {
						if d.latest.Demo {
							d.engine.Demo()
						} else {
							d.startSavedConnection()
						}
					}
				})
			}
		})
	}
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
