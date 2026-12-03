package main

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"github.com/tseiman/Multimeter-Mirror/internal/display"
	"github.com/tseiman/Multimeter-Mirror/internal/i18n"
)

// measMenu edits local calculation parameters; it never sends device commands.
func (d *dashboard) measMenu() {
	config := d.engine.DisplayConfig()
	if config.Mode != display.LayoutThree {
		return
	}
	options := config.Options
	form := widget.NewForm()
	var readers []func() error
	number := func(label string, value *float64) {
		entry := widget.NewEntry()
		entry.SetText(strconv.FormatFloat(*value, 'g', -1, 64))
		form.Append(i18n.T(label), entry)
		readers = append(readers, func() error {
			x, err := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(entry.Text), ",", "."), 64)
			if err != nil || math.IsNaN(x) || math.IsInf(x, 0) {
				return fmt.Errorf("%s: %s", i18n.T(label), i18n.T("Enter a finite number."))
			}
			*value = x
			return nil
		})
	}
	integer := func(label string, value *int) {
		entry := widget.NewEntry()
		entry.SetText(strconv.Itoa(*value))
		form.Append(i18n.T(label), entry)
		readers = append(readers, func() error {
			x, err := strconv.Atoi(strings.TrimSpace(entry.Text))
			if err != nil || x < 0 {
				return fmt.Errorf("%s: %s", i18n.T(label), i18n.T("Enter a nonnegative integer."))
			}
			*value = x
			return nil
		})
	}
	hint := "Parameters use base units, without prefixes. Changes affect this app only."
	switch config.Meas {
	case display.MeasPower:
		number("Wire resistance (Ω)", &options.WireResistance)
		hint = "Power requires DC voltage and DC current. Tap the second unit and explicitly select DC."
	case display.MeasStatistics:
		integer("Sample limit (0 = unlimited)", &options.StatsLimit)
	case display.MeasRMS:
		hint = "AC+DC RMS requires matching voltage or current components. Tap the second unit and select the opposite AC/DC component."
	case display.MeasDB:
		number("Reference (base unit)", &options.Reference)
	case display.MeasDBM:
		number("Reference resistance (Ω)", &options.Impedance)
	case display.MeasOffset:
		number("Offset (base unit)", &options.Offset)
	case display.MeasLimits:
		number("Lower limit (base unit)", &options.Lower)
		number("Upper limit (base unit)", &options.Upper)
	case display.MeasLogging:
		number("Log interval (seconds, minimum 0.05)", &options.LogInterval)
		integer("Log limit (0 = unlimited)", &options.LogLimit)
	}
	if config.Meas == display.MeasDB || config.Meas == display.MeasOffset || config.Meas == display.MeasLimits {
		units := []string{"V", "A", "Ω", "Hz", "F", "°C", "°F", "K"}
		if config.Meas == display.MeasDB {
			units = []string{"V", "A"}
		}
		unit := widget.NewSelect(units, func(value string) { options.ParamUnit = value })
		unit.PlaceHolder = i18n.T("Select a parameter base unit.")
		unit.SetSelected(options.ParamUnit)
		options.ParamUnit = unit.Selected
		form.Append(i18n.T("Parameter base unit"), unit)
	}
	apply := func() bool {
		for _, read := range readers {
			if err := read(); err != nil {
				dialog.ShowError(err, d.window)
				return false
			}
		}
		if !options.Valid() {
			dialog.ShowInformation(i18n.T("MEAS settings"), i18n.T("Check parameter ranges: positive references, lower ≤ upper, sample limit ≤ 50000, log interval ≥ 0.05 s."), d.window)
			return false
		}
		if (config.Meas == display.MeasDB || config.Meas == display.MeasOffset || config.Meas == display.MeasLimits) && options.ParamUnit == "" {
			dialog.ShowInformation(i18n.T("MEAS settings"), i18n.T("Select a parameter base unit."), d.window)
			return false
		}
		current := d.engine.DisplayConfig()
		if current.Meas != config.Meas || current.Mode != display.LayoutThree {
			return false
		}
		current.Options = options
		d.setDisplayConfig(current)
		return true
	}
	label := widget.NewLabel(i18n.T(hint))
	label.Wrapping = fyne.TextWrapWord
	contents := container.NewVBox(label, form)
	if config.Meas == display.MeasStatistics {
		contents.Add(widget.NewButton(i18n.T("Reset app statistics"), d.engine.ResetStatistics))
	}
	if config.Meas == display.MeasLogging {
		contents.Add(widget.NewButton(i18n.T("Start local CSV log"), func() {
			if !apply() {
				return
			}
			if err := d.engine.StartLocalLog(""); err != nil {
				dialog.ShowError(err, d.window)
			}
		}))
		contents.Add(widget.NewButton(i18n.T("Stop local CSV log"), func() {
			path, err := d.engine.StopLocalLog()
			if err != nil {
				dialog.ShowError(err, d.window)
			} else {
				dialog.ShowInformation(i18n.T("Local CSV log"), path, d.window)
			}
		}))
	}
	popup := dialog.NewCustomWithoutButtons(i18n.T("MEAS settings")+" · "+config.Meas.Label(), container.NewVScroll(contents), d.window)
	popup.SetButtons([]fyne.CanvasObject{widget.NewButton(i18n.T("Cancel"), popup.Hide), widget.NewButton(i18n.T("Apply"), func() {
		if apply() {
			popup.Hide()
		}
	})})
	popup.Resize(fyne.NewSize(min(float32(640), d.window.Canvas().Size().Width-32), min(float32(310), d.window.Canvas().Size().Height-24)))
	popup.Show()
}

func loadMeasOptions(raw string) display.MeasOptions {
	options := display.DefaultMeasOptions()
	if err := json.Unmarshal([]byte(raw), &options); err != nil || !options.Valid() {
		return display.DefaultMeasOptions()
	}
	return options
}
