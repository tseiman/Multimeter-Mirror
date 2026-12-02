package display

import (
	"github.com/tseiman/Multimeter-Mirror/internal/meter"
	"testing"
)

func TestRangeUsesActualFullScaleAndMagnitude(t *testing.T) {
	state := meter.State{Function: "VOLT", Range: 40}
	if r := MakeRange(-10, state); !r.Available || r.Fraction != 0.25 || r.Over {
		t.Fatalf("negative value: %+v", r)
	}
	if r := MakeRange(60, state); r.Fraction != 1 || !r.Over {
		t.Fatalf("overflow: %+v", r)
	}
	if r := MakeRange(10, meter.State{Function: "FREQ"}); r.Available {
		t.Fatal("invented a frequency range")
	}
	if len(matrixGlyphs()['0']) < 20 {
		t.Fatal("VFD font still uses a coarse matrix")
	}
}
