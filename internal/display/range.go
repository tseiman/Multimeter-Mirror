package display

import (
	"github.com/tseiman/Multimeter-Mirror/internal/meter"
	"math"
)

type RangeReading struct {
	Available              bool
	Value, Upper, Fraction float64
	Unit                   string
	Over                   bool
}

func MakeRange(value float64, state meter.State) RangeReading {
	upper := state.Range
	unit := state.Unit()
	if state.Function == "DIOD" {
		upper = 5
		unit = "V"
	}
	if state.Function == "CONT" {
		upper = 4000
		unit = "Ω"
	}
	if upper <= 0 || !finite(upper) || unit == "" || !finite(value) {
		return RangeReading{}
	}
	fraction := math.Abs(value) / upper
	return RangeReading{Available: true, Value: value, Upper: upper, Fraction: min(1, fraction), Unit: unit, Over: fraction > 1}
}
func finite(value float64) bool { return !math.IsNaN(value) && !math.IsInf(value, 0) }
