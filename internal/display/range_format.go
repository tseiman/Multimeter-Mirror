package display

import (
	"fmt"
	"math"
	"strings"

	"github.com/tseiman/Multimeter-Mirror/internal/meter"
)

// SecondaryRangeFunction maps only explicitly assigned, supported combinations.
// A function-specific range query does not discover which secondary mode is active.
func SecondaryRangeFunction(state meter.State, meaning SecondaryMeaning) string {
	if !meaning.Valid() {
		return ""
	}
	candidate := ""
	if meaning.Unit == "V" {
		candidate = "VOLT"
	} else if meaning.Unit == "A" {
		candidate = "CURR"
	} else {
		return ""
	}
	if meaning.Signal == "AC" {
		candidate += ":AC"
	} else if meaning.Signal != "DC" {
		return ""
	}
	allowed := map[string][]string{"VOLT": {"VOLT:AC", "CURR"}, "VOLT:AC": {"VOLT"}, "CURR": {"CURR:AC", "VOLT"}, "CURR:AC": {"CURR"}}
	for _, function := range allowed[state.Function] {
		if function == candidate {
			return candidate
		}
	}
	return ""
}

// Range-dependent decimal steps follow the manufacturer's range and ADC tables.
// Unknown functions, ranges and rates keep the established formatting.
func rangeStep(function string, upper float64, adc string) float64 {
	var ranges, steps []float64
	switch function {
	case "VOLT", "VOLT:AC":
		ranges = []float64{.4, 4, 40, 400, 750, 1000}
		steps = []float64{1e-6, 1e-5, 1e-4, 1e-3, .01, .01}
	case "CURR", "CURR:AC":
		ranges = []float64{.02, .2, 2, 10}
		steps = []float64{1e-7, 1e-6, 1e-5, 1e-4}
	case "RES", "FRES":
		ranges = []float64{400, 4e3, 4e4, 4e5, 4e6, 4e7, 250e6}
		steps = []float64{.001, .01, .1, 1, 10, 100, 1000}
	default:
		return 0
	}
	factor := 1.0
	switch strings.ToUpper(adc) {
	case "SLOW":
	case "MED", "MEDIUM", "FAST":
		factor = 10
	default:
		return 0
	}
	for i, r := range ranges {
		if math.Abs(upper-r) <= r*1e-8 {
			return steps[i] * factor
		}
	}
	return 0
}

func rangeNumber(value, upper, step float64, unit, prefix string, automaticPrefix bool) (string, string, bool) {
	if !validReading(value) || !finite(upper) || upper <= 0 {
		return "", "", false
	}
	if automaticPrefix {
		exponent := int(math.Floor(math.Log10(upper)/3)) * 3
		exponent = max(-12, min(9, exponent))
		if unit == "V" || unit == "A" {
			exponent = min(0, exponent)
		}
		prefix = map[int]string{-12: "p", -9: "n", -6: "µ", -3: "m", 0: "", 3: "k", 6: "M", 9: "G"}[exponent]
	}
	multiplier := (SecondaryMeaning{Prefix: prefix}).Multiplier()
	if multiplier == 0 {
		return "", "", false
	}
	if step <= 0 {
		return NumberText(value / multiplier), prefix + unit, true
	}
	decimals := max(0, int(math.Round(-math.Log10(step/multiplier))))
	if decimals > 12 {
		return "", "", false
	}
	rounded := math.Round(value/step) * step
	if rounded == 0 {
		rounded = 0
	} // Avoid a distracting negative zero after rounding.
	return fmt.Sprintf("%.*f", decimals, rounded/multiplier), prefix + unit, true
}

func SecondFieldWithRange(value float64, meaning SecondaryMeaning, state meter.State) Field {
	field := SecondField(value, meaning)
	function := SecondaryRangeFunction(state, meaning)
	if function == "" {
		return field
	}
	step := rangeStep(function, state.SecondRange, state.ADC)
	if number, unit, ok := rangeNumber(value, state.SecondRange, step, meaning.Unit, meaning.Prefix, true); ok {
		field.Number = number
		field.Unit = strings.TrimSpace(unit + " " + meaning.Signal)
	}
	return field
}
