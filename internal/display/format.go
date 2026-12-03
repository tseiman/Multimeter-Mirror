package display

import (
	"fmt"
	"math"
	"strings"

	"github.com/tseiman/Multimeter-Mirror/internal/i18n"
	"github.com/tseiman/Multimeter-Mirror/internal/meter"
)

type Role int

const (
	Main Role = iota
	Secondary
	Power
)

// SecondaryMeaning is entered by the user. Nothing in this type is inferred
// from screenshots, primary modes, ranges, or mathematical functions.
type SecondaryMeaning struct{ Unit, Prefix, Signal string }

var Units = []string{"V", "A", "Ω", "Hz", "W", "F", "°C", "K", "°F", "dB", "dBm"}
var Prefixes = []string{"", "p", "n", "µ", "m", "k", "M", "G"}
var Signals = []string{"", "DC", "AC", "AC+DC"}

func member(value string, choices []string) bool {
	for _, s := range choices {
		if value == s {
			return true
		}
	}
	return false
}
func (m SecondaryMeaning) Valid() bool {
	if !member(m.Unit, Units) || !member(m.Prefix, Prefixes) || !member(m.Signal, Signals) {
		return false
	}
	if (m.Unit == "dB" || m.Unit == "dBm" || m.Unit == "°C" || m.Unit == "K" || m.Unit == "°F") && (m.Prefix != "" || m.Signal != "") {
		return false
	}
	if m.Unit != "V" && m.Unit != "A" && m.Signal != "" {
		return false
	}
	return true
}
func (m SecondaryMeaning) Label() string {
	if !m.Valid() {
		return "?"
	}
	return strings.TrimSpace(m.Prefix + m.Unit + " " + m.Signal)
}
func (m SecondaryMeaning) Multiplier() float64 {
	return map[string]float64{"": 1, "p": 1e-12, "n": 1e-9, "µ": 1e-6, "m": 1e-3, "k": 1e3, "M": 1e6, "G": 1e9}[m.Prefix]
}

func NumberText(value float64) string {
	if math.IsNaN(value) || math.IsInf(value, 0) || math.Abs(value) > 9e36 {
		return "OVER"
	}
	if value == 0 {
		return "0.00000"
	}
	decimals := 5 - int(math.Floor(math.Log10(math.Abs(value))))
	if decimals < 0 || decimals > 8 {
		return fmt.Sprintf("%.6g", value)
	}
	return fmt.Sprintf("%.*f", decimals, value)
}
func Engineering(value float64, unit string) (string, string) {
	if math.Abs(value) > 9e36 || math.IsNaN(value) || math.IsInf(value, 0) {
		return "OVER", unit
	}
	if value == 0 {
		return "0.00000", unit
	}
	if !member(unit, []string{"V", "A", "Ω", "Hz", "W", "F"}) {
		return NumberText(value), unit
	}
	exponent := min(9, max(-12, int(math.Floor(math.Log10(math.Abs(value))/3))*3))
	prefix := map[int]string{-12: "p", -9: "n", -6: "µ", -3: "m", 0: "", 3: "k", 6: "M", 9: "G"}[exponent]
	return NumberText(value / math.Pow10(exponent)), prefix + unit
}

type Cell struct{ Label, Number, Unit string }

type Field struct {
	Cells                [6]Cell
	Grid, Local, Warning bool
	Hint                 string
	Role                 Role
	Label, Number, Unit  string
	Unknown, Manual      bool
}

func MainField(value float64, state meter.State) Field {
	field := Field{Role: Main}
	unit, signal := "", ""
	switch state.Function {
	case "VOLT":
		field.Label = i18n.T("Voltage")
		unit = "V"
		signal = "DC"
	case "VOLT:AC":
		field.Label = i18n.T("Voltage")
		unit = "V"
		signal = "AC"
	case "CURR":
		field.Label = i18n.T("Current")
		unit = "A"
		signal = "DC"
	case "CURR:AC":
		field.Label = i18n.T("Current")
		unit = "A"
		signal = "AC"
	case "RES":
		field.Label = i18n.T("Resistance · 2W")
		unit = "Ω"
	case "FRES":
		field.Label = i18n.T("Resistance · 4W")
		unit = "Ω"
	case "CAP":
		field.Label = i18n.T("Capacitance")
		unit = "F"
	case "FREQ", "FREQ:CURR":
		field.Label = i18n.T("Frequency")
		unit = "Hz"
	case "DIOD":
		field.Label = "Diode"
		unit = "V"
		if value >= 5 {
			return Field{Role: Main, Label: field.Label, Number: "OPEN", Unit: unit}
		}
	case "CONT":
		field.Label = i18n.T("Continuity")
		unit = "Ω"
		if value >= 4000 {
			return Field{Role: Main, Label: field.Label, Number: "OPEN", Unit: unit}
		}
	case "SENS":
		field.Label = i18n.T("Temperature")
		unit = map[string]string{"C": "°C", "K": "K", "F": "°F"}[state.TemperatureUnit]
	default:
		field.Label = state.Function
	}
	if unit == "" {
		field.Number = NumberText(value)
		field.Unit = "?"
		return field
	}
	field.Number, field.Unit = Engineering(value, unit)
	if number, rangedUnit, ok := rangeNumber(value, state.Range, rangeStep(state.Function, state.Range, state.ADC), unit, "", true); ok && state.ADC != "" {
		field.Number = number
		field.Unit = rangedUnit
	}
	if signal != "" {
		field.Unit += " " + signal
	}
	return field
}
func SecondField(value float64, meaning SecondaryMeaning) Field {
	field := Field{Role: Secondary, Label: i18n.T("unknown"), Number: NumberText(value), Unit: "?", Unknown: true}
	if meaning.Valid() {
		field.Label = map[string]string{"V": i18n.T("Voltage"), "A": i18n.T("Current"), "Ω": i18n.T("Resistance"), "Hz": i18n.T("Frequency"), "W": i18n.T("Power"), "F": i18n.T("Capacitance"), "°C": i18n.T("Temperature"), "K": i18n.T("Temperature"), "°F": i18n.T("Temperature"), "dB": i18n.T("Level"), "dBm": i18n.T("Level")}[meaning.Unit]
		field.Number = NumberText(value / meaning.Multiplier())
		field.Unit = meaning.Label()
		field.Unknown = false
		field.Manual = true
	}
	return field
}
func PowerField(value float64) Field {
	number, unit := Engineering(value, "W")
	return Field{Role: Power, Label: i18n.T("Power"), Number: number, Unit: unit}
}
