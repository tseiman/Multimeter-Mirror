package main

import (
	"context"
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/tseiman/Multimeter-Mirror/internal/display"
	"github.com/tseiman/Multimeter-Mirror/internal/i18n"
	"github.com/tseiman/Multimeter-Mirror/internal/meter"
)

// settingsPanel owns a draft. Only OK writes preferences and display settings.
// Connect, Disconnect and Demo are explicit live actions, independent of the draft.
type settingsPanel struct {
	dashboard                                                  *dashboard
	popup                                                      *widget.PopUp
	tabs                                                       *settingsSections
	config                                                     display.DisplayConfig
	layout, source                                             *widget.Select
	rangeCheck, background, resetStats, rangeFormat, plainFont *settingsToggle
	host, port                                                 *widget.Entry
	info                                                       *widget.Label
	parameters                                                 *fyne.Container
	readParameters                                             func() (display.MeasOptions, error)
	logAction                                                  *widget.Select
	logForm                                                    *fyne.Container
	ok, cancel, reset, connect, disconnect                     *widget.Button
	closed                                                     bool
}

func settingsHint(text string) *widget.Label {
	label := widget.NewLabel(i18n.T(text))
	label.Wrapping = fyne.TextWrapWord
	return label
}

func (d *dashboard) deviceMenu() {
	if d.settings != nil {
		return
	}
	s := &settingsPanel{dashboard: d, config: d.engine.DisplayConfig()}
	s.host = widget.NewEntry()
	s.host.SetText(d.app.Preferences().StringWithFallback("host", "R-HMC8012-00082.local"))
	s.host.SetPlaceHolder(i18n.T("Hostname or IP address"))
	s.port = widget.NewEntry()
	s.port.SetText(d.app.Preferences().StringWithFallback("port", "5025"))
	s.info = settingsHint("")
	s.info.Wrapping = fyne.TextWrapBreak
	s.info.SetText(d.latest.Status + "\n" + d.latest.Identity)
	s.rangeCheck = newSettingsToggle(i18n.T("Show range bar below the primary reading"))
	s.rangeCheck.SetChecked(d.rangeBar.Visible())
	s.rangeFormat = newSettingsToggle(i18n.T("Format readings using instrument range"))
	s.rangeFormat.SetChecked(s.config.FormatByRange)
	s.plainFont = newSettingsToggle(i18n.T("Use simple font instead of dot matrix"))
	s.plainFont.SetChecked(s.config.PlainFont)
	s.background = newSettingsToggle(i18n.T("Disconnect when app enters background"))
	s.background.SetChecked(d.app.Preferences().BoolWithFallback("disconnectInBackground", false))
	s.parameters = container.NewVBox()
	s.resetStats = newSettingsToggle(i18n.T("Reset app statistics when pressing OK"))
	s.logAction = widget.NewSelect([]string{i18n.T("No change"), i18n.T("Start"), i18n.T("Stop")}, nil)
	s.logAction.SetSelected(i18n.T("No change"))
	s.logForm = newSettingsForm(widget.NewFormItem(i18n.T("CSV recording on OK"), s.logAction))
	s.source = widget.NewSelect(nil, nil)
	for _, source := range display.MeasSources {
		s.source.Options = append(s.source.Options, source.Label())
	}
	s.source.SetSelected(s.config.Meas.Label())
	s.source.OnChanged = func(label string) {
		if s.readParameters != nil {
			if options, err := s.readParameters(); err == nil {
				s.config.Options = options
			}
		}
		for _, source := range display.MeasSources {
			if source.Label() == label {
				s.config.Meas = source
				break
			}
		}
		s.refreshParameters()
	}
	s.layout = widget.NewSelect([]string{"Auto", "Man 1", "Man 2", "Man 3"}, nil)
	s.layout.SetSelected(s.config.Mode.Badge())
	s.layout.OnChanged = func(label string) {
		for mode := display.LayoutAuto; mode <= display.LayoutThree; mode++ {
			if mode.Badge() == label {
				s.config.Mode = mode
				break
			}
		}
		s.updateMeasEnabled()
	}
	s.refreshParameters()
	displaySection := container.NewVScroll(container.NewVBox(
		newSettingsForm(widget.NewFormItem(i18n.T("Readout layout"), s.layout)),
		s.rangeCheck, s.rangeFormat, s.plainFont,
		settingsHint("Manual modes select app rows only. Missing readings show a dash. MEAS calculations use readings received by the app."),
	))
	measSection := container.NewVScroll(container.NewVBox(
		settingsHint("Select Man 3 in Display to enable MEAS. Parameters are applied with OK."),
		newSettingsForm(widget.NewFormItem(i18n.T("MEAS source"), s.source)), s.parameters, s.resetStats,
		s.logForm,
	))
	connectionContent := s.connectionSection()
	if runtime.GOOS == "ios" {
		connectionContent.Add(widget.NewSeparator())
		connectionContent.Add(s.background)
		connectionContent.Add(settingsHint("When disabled, the connection stays open. iOS may still suspend updates in the background. Keeping it active can use more battery."))
	}
	s.tabs = newSettingsSections(d.mobileLayout,
		container.NewTabItemWithIcon(i18n.T("Display"), theme.VisibilityIcon(), displaySection),
		container.NewTabItemWithIcon("MEAS", theme.ViewRefreshIcon(), measSection),
		container.NewTabItemWithIcon(i18n.T("Connection"), theme.ComputerIcon(), container.NewVScroll(connectionContent)),
		container.NewTabItemWithIcon("Demo", theme.MediaPlayIcon(), s.demoSection()),
	)
	tabSurface := s.tabs.view
	s.updateMeasEnabled()
	s.ok = widget.NewButton("OK", s.apply)
	s.ok.Importance = widget.HighImportance
	s.cancel = widget.NewButton(i18n.T("Cancel"), s.close)
	s.reset = widget.NewButton(i18n.T("Reset"), s.defaults)
	buttons := container.NewHBox(s.reset, layout.NewSpacer(), s.cancel, s.ok)
	if d.mobileLayout {
		buttons = container.New(touchFooterLayout{}, s.reset, s.cancel, s.ok)
	}
	header := widget.NewLabelWithStyle(i18n.T("Settings"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	body := container.NewBorder(container.NewVBox(header, widget.NewSeparator()), container.NewVBox(widget.NewSeparator(), buttons), nil, nil, tabSurface)
	content := container.NewPadded(body)
	if d.mobileLayout {
		content = container.New(layout.NewCustomPaddedLayout(8, 12, 12, 12), body)
	}
	s.popup = widget.NewModalPopUp(container.New(settingsCanvasLayout{d.window.Canvas()}, content), d.window.Canvas())
	_, safeSize := d.window.Canvas().InteractiveArea()
	s.popup.Resize(safeSize)
	d.settings = s
	s.popup.Show()
}

func (s *settingsPanel) refreshParameters() {
	editor, read := newMeasEditor(s.config.Meas, s.config.Options)
	s.parameters.Objects = []fyne.CanvasObject{editor}
	s.parameters.Refresh()
	s.readParameters = read
	s.updateMeasEnabled()
}
func (s *settingsPanel) updateMeasEnabled() {
	active := s.config.Mode == display.LayoutThree
	if s.tabs != nil {
		if active {
			s.tabs.EnableIndex(1)
		} else {
			if s.tabs.SelectedIndex() == 1 {
				s.tabs.SelectIndex(0)
			}
			s.tabs.DisableIndex(1)
		}
	}
	if active {
		s.source.Enable()
		s.parameters.Show()
	} else {
		s.source.Disable()
		s.parameters.Hide()
	}
	if active && s.config.Meas == display.MeasStatistics {
		s.resetStats.Show()
	} else {
		s.resetStats.Hide()
	}
	if active && s.config.Meas == display.MeasLogging {
		s.logAction.Enable()
		s.logForm.Show()
	} else {
		s.logAction.Disable()
		s.logForm.Hide()
	}
}
func (s *settingsPanel) defaults() {
	s.config = (display.DisplayConfig{Mode: display.LayoutAuto, Meas: display.MeasPower, FormatByRange: true}).Normalized()
	s.readParameters = nil
	s.layout.SetSelected("Auto")
	s.source.SetSelected(s.config.Meas.Label())
	s.rangeCheck.SetChecked(false)
	s.rangeFormat.SetChecked(true)
	s.plainFont.SetChecked(false)
	s.background.SetChecked(false)
	s.resetStats.SetChecked(false)
	s.host.SetText("R-HMC8012-00082.local")
	s.port.SetText("5025")
	s.logAction.SetSelected(i18n.T("No change"))
	s.refreshParameters()
}
func (s *settingsPanel) address() (string, string, error) {
	host := strings.TrimSpace(s.host.Text)
	port := strings.TrimSpace(s.port.Text)
	number, err := strconv.Atoi(port)
	if host == "" || strings.Contains(host, "/") || err != nil || number < 1 || number > 65535 {
		return "", "", fmt.Errorf("%s", i18n.T("Enter an instrument address and a valid port."))
	}
	return host, strconv.Itoa(number), nil
}
func (s *settingsPanel) apply() {
	host, port, err := s.address()
	if err != nil {
		s.tabs.SelectIndex(2)
		s.info.SetText(err.Error())
		return
	}
	if s.config.Mode == display.LayoutThree {
		options, err := s.readParameters()
		if err != nil {
			s.tabs.SelectIndex(1)
			dialog.ShowError(err, s.dashboard.window)
			return
		}
		s.config.Options = options
	}
	d := s.dashboard
	s.config.FormatByRange = s.rangeFormat.Checked
	s.config.PlainFont = s.plainFont.Checked
	d.setDisplayConfig(s.config)
	d.setRangeVisible(s.rangeCheck.Checked)
	d.app.Preferences().SetString("host", host)
	d.app.Preferences().SetString("port", port)
	d.app.Preferences().SetBool("disconnectInBackground", s.background.Checked)
	if s.config.Mode == display.LayoutThree && s.config.Meas == display.MeasStatistics && s.resetStats.Checked {
		d.engine.ResetStatistics()
	}
	if s.config.Mode == display.LayoutThree && s.config.Meas == display.MeasLogging {
		switch s.logAction.Selected {
		case i18n.T("Start"):
			if err := d.engine.StartLocalLog(""); err != nil {
				dialog.ShowError(err, d.window)
				return
			}
		case i18n.T("Stop"):
			path, err := d.engine.StopLocalLog()
			if err != nil {
				dialog.ShowError(err, d.window)
				return
			}
			dialog.ShowInformation(i18n.T("Local CSV log"), path, d.window)
		}
	}
	s.close()
}
func (s *settingsPanel) close() {
	s.closed = true
	if s.dashboard.cancelSearch != nil {
		s.dashboard.cancelSearch()
	}
	s.popup.Hide()
	s.dashboard.settings = nil
	s.dashboard.apply(s.dashboard.latest)
}

func (s *settingsPanel) connectionSection() *fyne.Container {
	d := s.dashboard
	s.connect = widget.NewButton(i18n.T("Connect"), func() {
		host, port, err := s.address()
		if err != nil {
			s.info.SetText(err.Error())
			return
		}
		if d.cancelCapture != nil {
			d.cancelCapture()
		}
		d.engine.Start(host, port)
		d.active = true
		s.info.SetText(i18n.T("Connecting …"))
	})
	s.connect.Importance = widget.HighImportance
	s.disconnect = widget.NewButton(i18n.T("Disconnect"), func() { d.stop(); s.info.SetText(i18n.T("Disconnected")) })
	choices := widget.NewSelect(nil, nil)
	choices.PlaceHolder = i18n.T("Discovered instruments")
	choices.Hide()
	var found []meter.Device
	choices.OnChanged = func(name string) {
		for _, device := range found {
			if name == device.Name {
				s.host.SetText(device.Address)
			}
		}
	}
	search := widget.NewButtonWithIcon(i18n.T("Find instruments"), theme.SearchIcon(), nil)
	search.OnTapped = func() {
		if d.cancelSearch != nil {
			d.cancelSearch()
		}
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		d.cancelSearch = cancel
		search.Disable()
		s.info.SetText(i18n.T("Searching the local network …"))
		go func() {
			devices, err := meter.Discover(ctx)
			fyne.Do(func() {
				if s.closed {
					return
				}
				search.Enable()
				if err != nil {
					s.info.SetText(err.Error())
					return
				}
				found = devices
				choices.Options = nil
				for _, device := range devices {
					choices.Options = append(choices.Options, device.Name)
				}
				choices.Refresh()
				choices.Show()
				s.info.SetText(fmt.Sprintf(i18n.T("%d instrument(s) found"), len(devices)))
			})
		}()
	}
	actions := fyne.CanvasObject(container.NewGridWithColumns(3, search, s.connect, s.disconnect))
	if d.mobileLayout {
		actions = container.NewVBox(search, s.connect, s.disconnect)
	}
	return container.NewVBox(
		newSettingsForm(widget.NewFormItem(i18n.T("Instrument"), s.host), widget.NewFormItem("Port", s.port)),
		actions, choices, s.info,
		settingsHint("Connect and Disconnect take effect immediately. The dialog stays open; OK saves the address for the next launch."),
	)
}
func (s *settingsPanel) demoSection() fyne.CanvasObject {
	ids := []string{display.DemoPower, display.DemoSecondary, display.DemoVoltage, display.DemoCurrent, display.DemoDiode, display.DemoContinuity}
	names := []string{i18n.T("Power"), i18n.T("Secondary reading"), i18n.T("Voltage"), i18n.T("Current"), "Diode", i18n.T("Continuity")}
	mode := widget.NewSelect(names, nil)
	mode.SetSelectedIndex(0)
	start := widget.NewButton(i18n.T("Start demo"), func() {
		d := s.dashboard
		if d.cancelCapture != nil {
			d.cancelCapture()
		}
		d.engine.SetDemoMode(ids[mode.SelectedIndex()])
		d.engine.Demo()
		d.active = true
	})
	return container.NewVScroll(container.NewVBox(settingsHint("Local demo starts immediately without an instrument connection."), mode, start))
}

// Follow the usable area, not the full canvas, when rotating or resizing.
type settingsCanvasLayout struct{ canvas fyne.Canvas }

func (l settingsCanvasLayout) MinSize([]fyne.CanvasObject) fyne.Size {
	_, size := l.canvas.InteractiveArea()
	return size
}
func (l settingsCanvasLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	for _, object := range objects {
		object.Move(fyne.NewPos(0, 0))
		object.Resize(size)
	}
}
