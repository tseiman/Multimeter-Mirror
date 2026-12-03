package display

import (
	"github.com/tseiman/Multimeter-Mirror/internal/meter"
	"testing"
)

func TestPrimaryRangeFormatting(t *testing.T) {
	for _, tc := range []struct {
		function, adc string
		upper, value  float64
		number, unit  string
	}{
		{"VOLT", "SLOW", .4, .0059614, "5.961", "mV DC"},
		{"VOLT", "FAST", .4, .0059614, "5.96", "mV DC"},
		{"VOLT", "MED", 4, .0059614, "0.0060", "V DC"},
		{"VOLT", "SLOW", 40, .042, "0.0420", "V DC"},
		{"VOLT", "MED", 40, -.00141844, "-0.001", "V DC"},
		{"VOLT", "MED", 40, .000041844, "0.000", "V DC"},
		{"VOLT", "SLOW", 1000, 800.123, "800.12", "V DC"},
		{"CURR", "FAST", .02, .000783115, "0.783", "mA DC"},
		{"CURR", "SLOW", 2, .000783115, "0.00078", "A DC"},
		{"RES", "SLOW", 4000, 42, "0.04200", "kΩ"},
		{"CAP", "FAST", 5e-9, 1e-12, "0.00100000", "nF"},
	} {
		for _, auto := range []bool{true, false} {
			f := MainField(tc.value, meter.State{Function: tc.function, Range: tc.upper, ADC: tc.adc, Auto: auto})
			if f.Number != tc.number || f.Unit != tc.unit {
				t.Fatalf("%+v auto=%v: got %+v", tc, auto, f)
			}
		}
	}
}

func TestSecondaryRangeFormattingUsesDevicePrefix(t *testing.T) {
	m := SecondaryMeaning{Unit: "A", Prefix: "", Signal: "DC"}
	state := meter.State{Function: "VOLT", ADC: "SLOW", SecondRange: .02}
	f := SecondFieldWithRange(.000783115, m, state)
	if f.Number != "0.7831" || f.Unit != "mA DC" {
		t.Fatal(f)
	}
	state.SecondRange = 2
	f = SecondFieldWithRange(.000783115, m, state)
	if f.Number != "0.00078" || f.Unit != "A DC" {
		t.Fatal(f)
	}
	m.Signal = ""
	f = SecondFieldWithRange(.000783115, m, state)
	if f != SecondField(.000783115, m) {
		t.Fatal("guessed secondary AC/DC")
	}
}

func TestRangeFormattingQueriesAndPrimaryWithoutBar(t *testing.T) {
	e, server, output := testManualEngine(t, DisplayConfig{Mode: LayoutTwo, Meas: MeasPower, FormatByRange: true}, "NULL", false, "0.02", "")
	first := nextReading(t, output)
	if first.Fields[0].Number != "6.0000" || first.Fields[0].Unit != "V DC" {
		t.Fatal(first.Fields)
	}
	if server.count("SENS:ADCR?") == 0 || server.count("SENS:VOLT:RANG?") == 0 {
		t.Fatal("range metadata not polled without bar")
	}
	if err := e.SetMeaning(SecondaryMeaning{Unit: "A", Signal: "DC"}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 20; i++ {
		s := nextReading(t, output)
		if len(s.Fields) > 1 && s.Fields[1].Unit == "mA DC" {
			if s.Fields[1].Number != "20.000" || server.count("SENS:CURR:RANG?") == 0 {
				t.Fatal(s.Fields)
			}
			return
		}
	}
	t.Fatal("secondary range formatting missing")
}
