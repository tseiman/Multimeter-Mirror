package display

import (
	"encoding/csv"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/tseiman/Multimeter-Mirror/internal/i18n"
	"github.com/tseiman/Multimeter-Mirror/internal/meter"
)

// MeasOptions contains only local calculation and recording settings, in base units.
type MeasOptions struct {
	Reference, Impedance, Offset, Lower, Upper, WireResistance float64
	ParamUnit                                                  string
	StatsLimit                                                 int
	LogInterval                                                float64
	LogLimit                                                   int
}

func DefaultMeasOptions() MeasOptions {
	return MeasOptions{Reference: 1, Impedance: 600, Upper: 1, LogInterval: 1}
}
func (o MeasOptions) Valid() bool {
	for _, x := range []float64{o.Reference, o.Impedance, o.Offset, o.Lower, o.Upper, o.WireResistance, o.LogInterval} {
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return false
		}
	}
	return o.Reference > 0 && o.Impedance > 0 && o.Lower <= o.Upper && o.WireResistance >= 0 && o.StatsLimit >= 0 && o.StatsLimit <= 50000 && o.LogInterval >= 0.05 && o.LogLimit >= 0
}

type RawReading struct {
	Primary, Secondary float64
	HasSecondary       bool
	State              meter.State
	Meaning            SecondaryMeaning
	At                 time.Time
}

func BaseUnit(state meter.State) string {
	switch state.Function {
	case "VOLT", "VOLT:AC", "DIOD":
		return "V"
	case "CURR", "CURR:AC":
		return "A"
	case "RES", "FRES", "CONT":
		return "Ω"
	case "FREQ", "FREQ:CURR":
		return "Hz"
	case "CAP":
		return "F"
	case "SENS":
		return map[string]string{"C": "°C", "K": "K", "F": "°F"}[state.TemperatureUnit]
	}
	return ""
}
func validReading(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) && math.Abs(x) <= 9e36 }

type localStatistics struct {
	Count, Invalid     uint64
	Min, Max, Mean, M2 float64
}

func (s *localStatistics) add(x float64, limit int) {
	if limit > 0 && s.Count >= uint64(limit) {
		return
	}
	if !validReading(x) {
		s.Invalid++
		return
	}
	s.Count++
	if s.Count == 1 {
		s.Min = x
		s.Max = x
		s.Mean = x
		return
	}
	s.Min = math.Min(s.Min, x)
	s.Max = math.Max(s.Max, x)
	delta := x - s.Mean
	s.Mean += delta / float64(s.Count)
	s.M2 += delta * (x - s.Mean)
}

type LocalMeas struct {
	stats             localStatistics
	statisticsActive  bool
	key               string
	limit             int
	logFile           *os.File
	writer            *csv.Writer
	LogPath, LogError string
	LogRows           uint64
	lastLog           time.Time
}

func (m *LocalMeas) ResetStatistics() { m.stats = localStatistics{} }
func (m *LocalMeas) Reset() {
	m.StopLog()
	m.stats = localStatistics{}
	m.statisticsActive = false
	m.key = ""
}
func (m *LocalMeas) Logging() bool { return m.logFile != nil }
func (m *LocalMeas) StartLog(dir string) error {
	if err := m.StopLog(); err != nil {
		return err
	}
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		dir = filepath.Join(home, "Documents", "Multimeter Mirror Logs")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	path := filepath.Join(dir, "MultimeterMirror_"+time.Now().Format("2006-01-02_15-04-05.000000000")+".csv")
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	writer := csv.NewWriter(file)
	if err = writer.Write([]string{"timestamp", "function", "primary", "primary_unit", "secondary", "secondary_unit", "secondary_signal"}); err != nil {
		file.Close()
		os.Remove(path)
		return err
	}
	writer.Flush()
	if err = writer.Error(); err != nil {
		file.Close()
		os.Remove(path)
		return err
	}
	m.logFile = file
	m.writer = writer
	m.LogPath = path
	m.LogError = ""
	m.LogRows = 0
	m.lastLog = time.Time{}
	return nil
}
func (m *LocalMeas) StopLog() error {
	if m.logFile == nil {
		return nil
	}
	m.writer.Flush()
	err := m.writer.Error()
	closeErr := m.logFile.Close()
	m.logFile = nil
	m.writer = nil
	if err == nil {
		err = closeErr
	}
	if err != nil {
		m.LogError = err.Error()
	}
	return err
}
func (m *LocalMeas) record(r RawReading, o MeasOptions) {
	if !m.Logging() || !validReading(r.Primary) {
		return
	}
	if !m.lastLog.IsZero() && r.At.Sub(m.lastLog) < time.Duration(o.LogInterval*float64(time.Second)) {
		return
	}
	second, unit, signal := "", "", ""
	if r.HasSecondary && r.Meaning.Valid() && validReading(r.Secondary) {
		second = strconv.FormatFloat(r.Secondary, 'g', -1, 64)
		unit = r.Meaning.Unit
		signal = r.Meaning.Signal
	}
	err := m.writer.Write([]string{r.At.Format(time.RFC3339Nano), r.State.Function, strconv.FormatFloat(r.Primary, 'g', -1, 64), BaseUnit(r.State), second, unit, signal})
	m.writer.Flush()
	if err == nil {
		err = m.writer.Error()
	}
	if err != nil {
		m.LogError = err.Error()
		m.StopLog()
		return
	}
	m.LogRows++
	m.lastLog = r.At
	if o.LogLimit > 0 && m.LogRows >= uint64(o.LogLimit) {
		m.StopLog()
	}
}
func localField(source MeasSource) Field {
	return Field{Role: Power, Label: source.Label(), Number: "-", Local: true}
}
func localNumber(field Field, x float64, unit string) Field {
	if !validReading(x) {
		return field
	}
	field.Number, field.Unit = Engineering(x, unit)
	return field
}

// Evaluate is called once per received primary sample, never by a redraw.
func (m *LocalMeas) Evaluate(r RawReading, c DisplayConfig) Field {
	c = c.Normalized()
	o := c.Options
	unit := BaseUnit(r.State)
	key := r.State.Function + "/" + unit
	if key != m.key || o.StatsLimit != m.limit {
		if m.key != "" && m.Logging() {
			m.StopLog()
			m.LogError = i18n.T("Measurement changed; start a new log.")
		}
		m.stats = localStatistics{}
		m.key = key
		m.limit = o.StatsLimit
	}
	active := c.Mode == LayoutThree && c.Meas == MeasStatistics
	if active != m.statisticsActive {
		m.ResetStatistics()
		m.statisticsActive = active
	}
	if active {
		m.stats.add(r.Primary, o.StatsLimit)
	}
	if c.Meas != MeasLogging && m.Logging() {
		m.StopLog()
	}
	if c.Meas == MeasLogging {
		m.record(r, o)
	}
	field := localField(c.Meas)
	if c.Meas == MeasStatistics {
		field.Grid = true
		labels := [6]string{"Min", "Max", i18n.T("Mean"), i18n.T("Sample count"), "StdDev", "Pk-Pk"}
		values := [6]float64{m.stats.Min, m.stats.Max, m.stats.Mean, float64(m.stats.Count), 0, m.stats.Max - m.stats.Min}
		if m.stats.Count > 1 {
			values[4] = math.Sqrt(math.Max(0, m.stats.M2/float64(m.stats.Count-1)))
		}
		for i, label := range labels {
			cell := Cell{Label: label, Number: "-"}
			if i == 3 {
				cell.Number = strconv.FormatUint(m.stats.Count, 10)
			} else if m.stats.Count > 0 && (i != 4 || m.stats.Count > 1) {
				cell.Number, cell.Unit = Engineering(values[i], unit)
			}
			field.Cells[i] = cell
		}
		if m.stats.Invalid > 0 {
			field.Hint = fmt.Sprintf(i18n.T("Invalid: %d"), m.stats.Invalid)
		}
		return field
	}
	if c.Meas == MeasLogging {
		field.Unit = i18n.T("rows")
		field.Number = strconv.FormatUint(m.LogRows, 10)
		if m.Logging() {
			field.Hint = i18n.T("Recording")
		} else {
			field.Hint = i18n.T("Stopped")
		}
		if m.LogPath != "" {
			field.Hint += " · " + filepath.Base(m.LogPath)
		}
		if m.LogError != "" {
			field.Hint = m.LogError
		}
		return field
	}
	if !validReading(r.Primary) || unit == "" {
		field.Hint = i18n.T("No valid primary reading or unsupported primary unit.")
		return field
	}
	switch c.Meas {
	case MeasPower:
		voltage, current := 0.0, 0.0
		if !r.HasSecondary || !validReading(r.Secondary) || !r.Meaning.Valid() || r.Meaning.Signal != "DC" {
			field.Hint = i18n.T("Assign a DC voltage/current secondary unit.")
			return field
		}
		switch {
		case r.State.Function == "VOLT" && r.Meaning.Unit == "A":
			voltage, current = r.Primary, r.Secondary
		case r.State.Function == "CURR" && r.Meaning.Unit == "V":
			current, voltage = r.Primary, r.Secondary
		default:
			field.Hint = i18n.T("DC voltage and DC current are required.")
			return field
		}
		return localNumber(field, voltage*current-current*current*o.WireResistance, "W")
	case MeasRMS:
		if !r.HasSecondary || !validReading(r.Secondary) || !r.Meaning.Valid() || r.Meaning.Unit != unit {
			field.Hint = i18n.T("Matching AC and DC components are required.")
			return field
		}
		dc, ac := 0.0, 0.0
		switch {
		case (r.State.Function == "VOLT" || r.State.Function == "CURR") && r.Meaning.Signal == "AC":
			dc, ac = r.Primary, r.Secondary
		case (r.State.Function == "VOLT:AC" || r.State.Function == "CURR:AC") && r.Meaning.Signal == "DC":
			ac, dc = r.Primary, r.Secondary
		default:
			field.Hint = i18n.T("Matching AC and DC components are required.")
			return field
		}
		if ac < 0 {
			field.Hint = i18n.T("The AC component must be nonnegative.")
			return field
		}
		field = localNumber(field, math.Hypot(ac, dc), unit)
		field.Unit += " AC+DC"
		return field
	case MeasDB:
		if (unit != "V" && unit != "A") || o.ParamUnit != unit {
			field.Hint = i18n.T("Set the reference and its base unit.")
			return field
		}
		field.Unit = "dB"
		if r.Primary == 0 {
			field.Number = "-INF"
			return field
		}
		field.Number = NumberText(20 * math.Log10(math.Abs(r.Primary)/o.Reference))
		return field
	case MeasDBM:
		power := 0.0
		if unit == "V" {
			power = r.Primary * r.Primary / o.Impedance
		} else if unit == "A" {
			power = r.Primary * r.Primary * o.Impedance
		} else {
			field.Hint = i18n.T("dBm requires voltage or current and a reference resistance.")
			return field
		}
		field.Unit = "dBm"
		if power == 0 {
			field.Number = "-INF"
			return field
		}
		field.Number = NumberText(10 * math.Log10(power/0.001))
		return field
	case MeasOffset:
		if o.ParamUnit != unit {
			field.Hint = i18n.T("Set the offset and its base unit.")
			return field
		}
		return localNumber(field, r.Primary-o.Offset, unit)
	case MeasLimits:
		if o.ParamUnit != unit {
			field.Hint = i18n.T("Set the limits and their base unit.")
			return field
		}
		field.Number = "PASS"
		if r.Primary < o.Lower || r.Primary > o.Upper {
			field.Number = "FAIL"
			field.Warning = true
		}
		low, lu := Engineering(o.Lower, unit)
		high, hu := Engineering(o.Upper, unit)
		field.Hint = fmt.Sprintf("%s %s … %s %s", low, lu, high, hu)
		return field
	}
	return field
}
