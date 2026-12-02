package display

import (
	"bufio"
	"context"
	"fmt"
	"github.com/tseiman/Multimeter-Mirror/internal/i18n"
	"github.com/tseiman/Multimeter-Mirror/internal/meter"
	"image/color"
	"net"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestManualSecondNeverGuesses(t *testing.T) {
	raw := SecondField(0.012, SecondaryMeaning{})
	if raw.Unit != "?" || !raw.Unknown || raw.Manual {
		t.Fatalf("guessed: %+v", raw)
	}
	meaning := SecondaryMeaning{Unit: "A", Prefix: "m", Signal: "DC"}
	chosen := SecondField(0.012, meaning)
	if chosen.Number != "12.0000" || chosen.Unit != "mA DC" || chosen.Unknown || !chosen.Manual {
		t.Fatalf("manual: %+v", chosen)
	}
	for _, bad := range []SecondaryMeaning{{Unit: "imaginary"}, {Unit: "°C", Prefix: "m"}, {Unit: "Ω", Signal: "AC"}} {
		if bad.Valid() {
			t.Fatalf("invalid accepted: %+v", bad)
		}
	}
	e := NewEngine(func(Snapshot) {})
	if err := e.SetMeaning(meaning); err != nil {
		t.Fatal(err)
	}
	e.Stop()
	if e.Meaning().Valid() {
		t.Fatal("meaning leaked into another connection")
	}
}
func TestPrimaryModes(t *testing.T) {
	for _, tc := range []struct {
		mode                string
		value               float64
		label, number, unit string
	}{
		{"VOLT", 6.0023, i18n.T("Voltage"), "6.00230", "V DC"},
		{"CURR", 0.012345, i18n.T("Current"), "12.3450", "mA DC"},
		{"DIOD", 0.612345, "Diode", "612.345", "mV"},
		{"DIOD", 9.9e37, "Diode", "OPEN", "V"},
		{"CONT", 0.125, i18n.T("Continuity"), "125.000", "mΩ"},
		{"CONT", 1e9, i18n.T("Continuity"), "OPEN", "Ω"},
	} {
		field := MainField(tc.value, meter.State{Function: tc.mode})
		if field.Label != tc.label || field.Number != tc.number || field.Unit != tc.unit {
			t.Fatalf("%s: %+v", tc.mode, field)
		}
	}
}
func TestMissingSecondDoesNotBlockPrimary(t *testing.T) {
	left, right := net.Pipe()
	client := meter.FromConn(left)
	defer client.Close()
	var counts atomic.Int32
	unexpected := make(chan string, 1)
	go func() {
		defer right.Close()
		reader := bufio.NewReader(right)
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				return
			}
			q := strings.TrimSpace(line)
			reply := ""
			switch q {
			case "*IDN?":
				reply = "HAMEG,HMC8012,TEST,01.400"
			case "SENS:FUNC?":
				reply = "VOLT"
			case "CONF?":
				reply = "VOLT,4"
			case "CALC:FUNC?":
				reply = "NULL"
			case "CALC:STAT?":
				reply = "0"
			case "FETC?":
				counts.Add(1)
				reply = "1.23456"
			default:
				select {
				case unexpected <- q:
				default:
				}
				return
			}
			if _, err := fmt.Fprintln(right, reply); err != nil {
				return
			}
		}
	}()
	e := NewEngine(func(Snapshot) {})
	optionalClosed := make(chan struct{})
	e.secondaryDial = func(ctx context.Context, address string) (*meter.Client, error) {
		a, b := net.Pipe()
		go func() {
			defer close(optionalClosed)
			defer b.Close()
			buf := make([]byte, 64)
			_, _ = b.Read(buf)
			time.Sleep(800 * time.Millisecond)
		}()
		return meter.FromConn(a), nil
	}
	ctx := e.begin()
	done := make(chan error, 1)
	go func() { s := Snapshot{}; done <- e.session(ctx, "not-a-device", client, &s) }()
	time.Sleep(260 * time.Millisecond)
	e.Stop()
	client.Close()
	<-done
	if got := counts.Load(); got < 4 {
		t.Fatalf("primary blocked: %d samples", got)
	}
	select {
	case q := <-unexpected:
		t.Fatalf("unexpected command: %s", q)
	default:
	}
	<-optionalClosed
}
func TestVFDContainsLightAndFaintMatrix(t *testing.T) {
	img := DrawVFD("-12.3456", color.NRGBA{139, 255, 209, 255}, 600, 80)
	lit, dim := 0, 0
	for y := 0; y < 80; y++ {
		for x := 0; x < 600; x++ {
			c := img.RGBAAt(x, y)
			if c.G > 200 {
				lit++
			}
			if c.G > 0 && c.G < 20 {
				dim++
			}
		}
	}
	if lit == 0 || dim == 0 {
		t.Fatal("VFD has no lit glyphs or phosphor matrix")
	}
}

func TestACVoltageFrequencyUsesCorrectValuesOnPrimaryStream(t *testing.T) {
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	go func() {
		r := bufio.NewReader(b)
		for {
			q, err := r.ReadString('\n')
			if err != nil {
				return
			}
			reply, ok := map[string]string{"*IDN?": "HAMEG,HMC8012,TEST,01.400", "SENS:FUNC?": "\"FREQ\"", "CONF?": "\"FREQ:VOLT,7.0000000E+05\"", "CALC:FUNC?": "NULL", "CALC:STAT?": "0", "FETC?": "1.88462257E-01", "FETC2?": "5.01789337E+02"}[strings.TrimSpace(q)]
			if !ok {
				return
			}
			if _, err = fmt.Fprintln(b, reply); err != nil {
				return
			}
		}
	}()
	snapshots := make(chan Snapshot, 10)
	e := NewEngine(func(s Snapshot) { snapshots <- s })
	e.secondaryDial = func(context.Context, string) (*meter.Client, error) {
		t.Error("frequency requested extra connection")
		return nil, fmt.Errorf("forbidden")
	}
	ctx := e.begin()
	done := make(chan error, 1)
	go func() { s := Snapshot{}; done <- e.session(ctx, "fixture", meter.FromConn(a), &s) }()
	select {
	case s := <-snapshots:
		if len(s.Fields) != 2 || s.Fields[0].Label != i18n.T("Voltage") || s.Fields[0].Unit != "mV AC" || s.Fields[0].Number != "188.462" || s.Fields[1].Number != "501.789" || s.Fields[1].Unit != "?" {
			t.Fatalf("wrong mapping: %+v", s.Fields)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no frequency secondary")
	}
	e.Stop()
	a.Close()
	<-done
}

func TestConnectionStopsAfterThreeFailures(t *testing.T) {
	var attempts int
	var last Snapshot
	e := NewEngine(func(s Snapshot) { last = s })
	e.retryDelay = time.Millisecond
	e.primaryDial = func(context.Context, string) (*meter.Client, error) { attempts++; return nil, fmt.Errorf("offline") }
	ctx := e.begin()
	e.run(ctx, "offline")
	if attempts != 3 || last.Connected || !strings.Contains(last.Status, i18n.T("Settings")) {
		t.Fatalf("attempts=%d status=%+v", attempts, last)
	}
}
func TestSecondaryLabelsFollowExplicitUnit(t *testing.T) {
	if f := SecondField(123, SecondaryMeaning{}); f.Label != i18n.T("unknown") {
		t.Fatal(f)
	}
	if f := SecondField(123, SecondaryMeaning{Unit: "Hz"}); f.Label != i18n.T("Frequency") {
		t.Fatal(f)
	}
}
