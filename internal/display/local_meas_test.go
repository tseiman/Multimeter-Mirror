package display

import (
	"encoding/csv"
	"github.com/tseiman/Multimeter-Mirror/internal/meter"
	"image/color"
	"math"
	"os"
	"testing"
	"time"
)

func TestLocalStatisticsAndReset(t *testing.T) {
	var m LocalMeas
	c := DisplayConfig{Mode: LayoutThree, Meas: MeasStatistics}
	var f Field
	for _, x := range []float64{1, 2, math.NaN(), 3} {
		f = m.Evaluate(RawReading{Primary: x, State: meter.State{Function: "VOLT"}}, c)
	}
	if !f.Grid || f.Cells[0].Number != "1.00000" || f.Cells[1].Number != "3.00000" || f.Cells[2].Number != "2.00000" || f.Cells[3].Number != "3" || f.Cells[4].Number != "1.00000" || f.Cells[5].Number != "2.00000" {
		t.Fatalf("bad statistics: %+v", f)
	}
	m.ResetStatistics()
	f = m.Evaluate(RawReading{Primary: 5, State: meter.State{Function: "VOLT"}}, c)
	if f.Cells[3].Number != "1" || f.Cells[4].Number != "-" {
		t.Fatal(f)
	}
}

func TestLocalPowerRequiresExplicitDCMeaning(t *testing.T) {
	var m LocalMeas
	r := RawReading{Primary: 2, Secondary: 3, HasSecondary: true, State: meter.State{Function: "VOLT"}, Meaning: SecondaryMeaning{Unit: "A"}}
	c := DisplayConfig{Mode: LayoutThree, Meas: MeasPower}
	if f := m.Evaluate(r, c); f.Number != "-" {
		t.Fatal(f)
	}
	r.Meaning.Signal = "DC"
	if f := m.Evaluate(r, c); f.Number != "6.00000" || f.Unit != "W" {
		t.Fatal(f)
	}
}

func TestMissingVFDValueIsThinStroke(t *testing.T) {
	img := DrawVFD("-", color.NRGBA{121, 205, 255, 255}, 600, 90)
	minY, maxY := 90, -1
	for y := 0; y < 90; y++ {
		for x := 0; x < 600; x++ {
			if img.RGBAAt(x, y).A > 100 {
				minY = min(minY, y)
				maxY = max(maxY, y)
			}
		}
	}
	if maxY < minY || maxY-minY > 6 {
		t.Fatalf("missing value stretched vertically: %d..%d", minY, maxY)
	}
}

func TestAllLocalMeasSources(t *testing.T) {
	for _, tc := range []struct {
		name                   string
		source                 MeasSource
		primary, secondary     float64
		function, unit, signal string
		adjust                 func(*MeasOptions)
		number, resultUnit     string
	}{
		{"power", MeasPower, 2, 3, "VOLT", "A", "DC", nil, "6.00000", "W"},
		{"power current primary", MeasPower, 3, 2, "CURR", "V", "DC", nil, "6.00000", "W"},
		{"wire loss", MeasPower, 2, 3, "VOLT", "A", "DC", func(o *MeasOptions) { o.WireResistance = .1 }, "5.10000", "W"},
		{"AC power rejected", MeasPower, 2, 3, "VOLT:AC", "A", "AC", nil, "-", ""},
		{"RMS", MeasRMS, 3, 4, "VOLT", "V", "AC", nil, "5.00000", "V AC+DC"},
		{"RMS AC primary", MeasRMS, 4, 3, "CURR:AC", "A", "DC", nil, "5.00000", "A AC+DC"},
		{"RMS mismatched", MeasRMS, 3, 4, "VOLT", "A", "AC", nil, "-", ""},
		{"relative dB", MeasDB, 10, 0, "VOLT", "", "", func(o *MeasOptions) { o.ParamUnit = "V" }, "20.0000", "dB"},
		{"dB zero", MeasDB, 0, 0, "VOLT", "", "", func(o *MeasOptions) { o.ParamUnit = "V" }, "-INF", "dB"},
		{"dB unconfigured", MeasDB, 10, 0, "VOLT", "", "", nil, "-", ""},
		{"dBm", MeasDBM, 1, 0, "VOLT", "", "", func(o *MeasOptions) { o.Impedance = 1000 }, "0.00000", "dBm"},
		{"offset", MeasOffset, 3, 0, "VOLT", "", "", func(o *MeasOptions) { o.ParamUnit = "V"; o.Offset = 1 }, "2.00000", "V"},
		{"limits inclusive", MeasLimits, 1, 0, "VOLT", "", "", func(o *MeasOptions) { o.ParamUnit = "V" }, "PASS", ""},
		{"limits fail", MeasLimits, 2, 0, "VOLT", "", "", func(o *MeasOptions) { o.ParamUnit = "V" }, "FAIL", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var m LocalMeas
			options := DefaultMeasOptions()
			if tc.adjust != nil {
				tc.adjust(&options)
			}
			f := m.Evaluate(RawReading{Primary: tc.primary, Secondary: tc.secondary, HasSecondary: true, State: meter.State{Function: tc.function}, Meaning: SecondaryMeaning{Unit: tc.unit, Signal: tc.signal}}, DisplayConfig{Mode: LayoutThree, Meas: tc.source, Options: options})
			if f.Number != tc.number || f.Unit != tc.resultUnit {
				t.Fatalf("got %+v, want %s %s", f, tc.number, tc.resultUnit)
			}
			if tc.number == "-" && f.Hint == "" {
				t.Fatal("missing result has no explanation")
			}
			if tc.number == "FAIL" && !f.Warning {
				t.Fatal("missing warning")
			}
		})
	}
}

func TestLocalLoggingIntervalAndLimit(t *testing.T) {
	var m LocalMeas
	if err := m.StartLog(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	options := DefaultMeasOptions()
	options.LogLimit = 2
	c := DisplayConfig{Mode: LayoutThree, Meas: MeasLogging, Options: options}
	start := time.Now()
	for _, delta := range []time.Duration{0, time.Millisecond * 100, time.Second} {
		m.Evaluate(RawReading{Primary: 2, State: meter.State{Function: "VOLT"}, At: start.Add(delta)}, c)
	}
	if m.Logging() || m.LogRows != 2 {
		t.Fatalf("log state: %v / %d", m.Logging(), m.LogRows)
	}
	file, err := os.Open(m.LogPath)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	rows, err := csv.NewReader(file).ReadAll()
	if err != nil || len(rows) != 3 || rows[1][2] != "2" || rows[1][3] != "V" {
		t.Fatalf("bad CSV: %v %v", rows, err)
	}
}

func TestStatisticsRunsOnlyWhileSelectedAndRestarts(t *testing.T) {
	var m LocalMeas
	c := DisplayConfig{Mode: LayoutThree, Meas: MeasPower}
	sample := func(value float64) Field {
		return m.Evaluate(RawReading{Primary: value, State: meter.State{Function: "VOLT"}}, c)
	}
	sample(100)
	if m.stats.Count != 0 {
		t.Fatal("statistics running in power mode")
	}
	c.Meas = MeasStatistics
	f := sample(2)
	if f.Cells[3].Number != "1" || f.Cells[0].Number != "2.00000" {
		t.Fatal(f)
	}
	sample(4)
	c.Meas = MeasRMS
	sample(500)
	if m.stats.Count != 0 {
		t.Fatal("statistics retained while deselected")
	}
	c.Meas = MeasStatistics
	f = sample(7)
	if f.Cells[3].Number != "1" || f.Cells[0].Number != "7.00000" || f.Cells[2].Number != "7.00000" {
		t.Fatal(f)
	}
	c.Mode = LayoutTwo
	sample(99)
	if m.stats.Count != 0 {
		t.Fatal("statistics running outside Man 3")
	}
	c.Mode = LayoutThree
	f = sample(9)
	if f.Cells[3].Number != "1" || f.Cells[0].Number != "9.00000" {
		t.Fatal(f)
	}
}

func TestStatisticsSelectionResetsWithoutInterveningSample(t *testing.T) {
	e := NewEngine(func(Snapshot) {})
	c := DisplayConfig{Mode: LayoutThree, Meas: MeasStatistics}
	e.SetDisplayConfig(c)
	r := RawReading{Primary: 2, State: meter.State{Function: "VOLT"}}
	e.evaluateMeas(r, c)
	c.Meas = MeasPower
	e.SetDisplayConfig(c)
	c.Meas = MeasStatistics
	e.SetDisplayConfig(c)
	r.Primary = 8
	f := e.evaluateMeas(r, c)
	if f.Cells[3].Number != "1" || f.Cells[0].Number != "8.00000" {
		t.Fatal(f)
	}
}

func TestStatisticsIgnoresSampleFromPreviousSelection(t *testing.T) {
	e := NewEngine(func(Snapshot) {})
	old := DisplayConfig{Mode: LayoutThree, Meas: MeasStatistics}
	e.SetDisplayConfig(old)
	current := DisplayConfig{Mode: LayoutThree, Meas: MeasPower}
	e.SetDisplayConfig(current)
	e.evaluateMeas(RawReading{Primary: 99, State: meter.State{Function: "VOLT"}}, old)
	e.mathMu.Lock()
	count := e.localMeas.stats.Count
	e.mathMu.Unlock()
	if count != 0 {
		t.Fatal("in-flight statistics sample counted after deselection")
	}
}
