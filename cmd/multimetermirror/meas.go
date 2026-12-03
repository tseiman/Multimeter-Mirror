package main

import (
	"encoding/json"
	"fmt"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/tseiman/Multimeter-Mirror/internal/display"
	"github.com/tseiman/Multimeter-Mirror/internal/i18n"
	"math"
	"strconv"
	"strings"
)

func (d *dashboard) measMenu() {
	if d.engine.DisplayConfig().Mode != display.LayoutThree {
		return
	}
	d.deviceMenu()
	d.settings.tabs.SelectIndex(1)
}

// newMeasEditor keeps edits in a draft until the settings dialog is confirmed.
func newMeasEditor(source display.MeasSource, initial display.MeasOptions) (*fyne.Container, func() (display.MeasOptions, error)) {
	options := initial
	form := newSettingsForm()
	var readers []func() error
	number := func(label string, value *float64) {
		entry := widget.NewEntry()
		entry.SetText(strconv.FormatFloat(*value, 'g', -1, 64))
		appendSettingsField(form, i18n.T(label), entry)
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
		appendSettingsField(form, i18n.T(label), entry)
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
	switch source {
	case display.MeasPower:
		number("Wire resistance (Ω)", &options.WireResistance)
		hint = "Power requires DC voltage and DC current. Tap the second unit and explicitly select DC."
	case display.MeasStatistics:
		hint = "Collects samples only while Statistics is selected. Selecting it again starts from zero."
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
	if source == display.MeasDB || source == display.MeasOffset || source == display.MeasLimits {
		units := []string{"V", "A", "Ω", "Hz", "F", "°C", "°F", "K"}
		if source == display.MeasDB {
			units = []string{"V", "A"}
		}
		unit := widget.NewSelect(units, func(value string) { options.ParamUnit = value })
		unit.PlaceHolder = i18n.T("Choose unit")
		unit.SetSelected(options.ParamUnit)
		options.ParamUnit = unit.Selected
		appendSettingsField(form, i18n.T("Parameter base unit"), unit)
	}

	label := widget.NewLabel(i18n.T(hint))
	label.Wrapping = fyne.TextWrapWord
	read := func() (display.MeasOptions, error) {
		for _, read := range readers {
			if err := read(); err != nil {
				return initial, err
			}
		}
		if !options.Valid() {
			return initial, fmt.Errorf("%s", i18n.T("Check parameter ranges: positive references, lower ≤ upper, sample limit ≤ 50000, log interval ≥ 0.05 s."))
		}
		if (source == display.MeasDB || source == display.MeasOffset || source == display.MeasLimits) && options.ParamUnit == "" {
			return initial, fmt.Errorf("%s", i18n.T("Select a parameter base unit."))
		}
		return options, nil
	}
	return container.NewVBox(label, form), read
}

func loadMeasOptions(raw string) display.MeasOptions {
	options := display.DefaultMeasOptions()
	if err := json.Unmarshal([]byte(raw), &options); err != nil || !options.Valid() {
		return display.DefaultMeasOptions()
	}
	return options
}
