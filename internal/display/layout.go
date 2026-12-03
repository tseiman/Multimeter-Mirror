package display

import (
	"strconv"

	"github.com/tseiman/Multimeter-Mirror/internal/i18n"
	"github.com/tseiman/Multimeter-Mirror/internal/meter"
)

// LayoutMode changes the app's readout and query plan, never the instrument configuration.
type LayoutMode int

const (
	LayoutAuto LayoutMode = iota
	LayoutOne
	LayoutTwo
	LayoutThree
)

func (m LayoutMode) Valid() bool { return m >= LayoutAuto && m <= LayoutThree }
func (m LayoutMode) Badge() string {
	switch m {
	case LayoutOne:
		return "Man 1"
	case LayoutTwo:
		return "Man 2"
	case LayoutThree:
		return "Man 3"
	}
	return "Auto"
}

type MeasSource string

const (
	MeasPower      MeasSource = "power"
	MeasStatistics MeasSource = "statistics"
	MeasLimits     MeasSource = "limits"
	MeasRMS        MeasSource = "rms"
	MeasDB         MeasSource = "db"
	MeasDBM        MeasSource = "dbm"
	MeasOffset     MeasSource = "offset"
	MeasLogging    MeasSource = "logging"
	MeasMean       MeasSource = "mean"
	MeasMinimum    MeasSource = "minimum"
	MeasMaximum    MeasSource = "maximum"
	MeasCount      MeasSource = "count"
)

var MeasSources = []MeasSource{MeasPower, MeasStatistics, MeasLimits, MeasRMS, MeasDB, MeasDBM, MeasOffset, MeasLogging}

func (s MeasSource) Valid() bool {
	for _, v := range MeasSources {
		if s == v {
			return true
		}
	}
	return false
}
func (s MeasSource) Label() string {
	switch s {
	case MeasStatistics:
		return i18n.T("Statistics")
	case MeasLimits:
		return i18n.T("Limits")
	case MeasRMS:
		return "AC+DC RMS"
	case MeasDB:
		return "dB"
	case MeasDBM:
		return "dBm"
	case MeasOffset:
		return i18n.T("Offset / relative")
	case MeasLogging:
		return i18n.T("Logging")
	case MeasMean:
		return i18n.T("Mean")
	case MeasMinimum:
		return i18n.T("Minimum")
	case MeasMaximum:
		return i18n.T("Maximum")
	case MeasCount:
		return i18n.T("Sample count")
	default:
		return i18n.T("Power")
	}
}

// Query returns only documented queries for a currently active matching calculation.
func (s MeasSource) Query(state meter.State) string {
	if s == MeasPower {
		if state.Power() {
			return "CALC:POW?"
		}
		return ""
	}
	if !state.CalculationOn || state.Calculation != "AVER" {
		return ""
	}
	switch s {
	case MeasMean:
		return "CALC:AVER:AVER?"
	case MeasMinimum:
		return "CALC:AVER:MIN?"
	case MeasMaximum:
		return "CALC:AVER:MAX?"
	case MeasCount:
		return "CALC:AVER:COUN?"
	}
	return ""
}
func (s MeasSource) Field(value float64, state meter.State) Field {
	var field Field
	switch s {
	case MeasPower:
		field = PowerField(value)
	case MeasCount:
		field = Field{Number: strconv.FormatFloat(value, 'f', 0, 64)}
	default:
		field = MainField(value, state)
	}
	field.Role = Power
	field.Label = s.Label()
	return field
}

type DisplayConfig struct {
	PlainFont     bool
	FormatByRange bool
	Mode          LayoutMode
	Meas          MeasSource
	Options       MeasOptions
}

func (c DisplayConfig) Normalized() DisplayConfig {
	if !c.Mode.Valid() {
		c.Mode = LayoutAuto
	}
	if c.Meas == MeasMean || c.Meas == MeasMinimum || c.Meas == MeasMaximum || c.Meas == MeasCount {
		c.Meas = MeasStatistics
	}
	if !c.Meas.Valid() {
		c.Meas = MeasPower
	}
	if !c.Options.Valid() {
		c.Options = DefaultMeasOptions()
	}
	return c
}

// LayoutFields keeps manual slots stable, including when a value has not arrived.
// A missing sample is never represented by a numeric zero or a previous reading.
func LayoutFields(fields []Field, config DisplayConfig, meaning SecondaryMeaning) []Field {
	config = config.Normalized()
	if config.Mode == LayoutAuto {
		return fields
	}
	result := []Field{{Role: Main, Label: i18n.T("Reading"), Number: "-"}}
	if config.Mode >= LayoutTwo {
		field := SecondField(0, meaning)
		field.Number = "-"
		result = append(result, field)
	}
	if config.Mode >= LayoutThree {
		result = append(result, Field{Role: Power, Label: config.Meas.Label(), Number: "-"})
	}
	for _, field := range fields {
		if field.Role >= Main && int(field.Role) < len(result) {
			result[field.Role] = field
		}
	}
	return result
}
