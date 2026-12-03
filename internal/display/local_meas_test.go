package display

import (
	"github.com/tseiman/Multimeter-Mirror/internal/meter"
	"image/color"
	"math"
	"testing"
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
