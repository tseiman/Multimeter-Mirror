package display

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tseiman/Multimeter-Mirror/internal/meter"
)

func TestManualSlotsAndAutoRestoration(t *testing.T) {
	meaning := SecondaryMeaning{Unit: "A", Prefix: "m", Signal: "DC"}
	source := []Field{MainField(6, meter.State{Function: "VOLT"}), PowerField(0.1)}
	fields := LayoutFields(source, DisplayConfig{Mode: LayoutThree, Meas: MeasPower}, meaning)
	if len(fields) != 3 || fields[1].Role != Secondary || fields[1].Number != "-" || fields[1].Unit != "mA DC" || fields[2].Number == "-" {
		t.Fatalf("missing slot displaced power: %+v", fields)
	}
	for mode := LayoutOne; mode <= LayoutThree; mode++ {
		fields := LayoutFields(nil, DisplayConfig{Mode: mode}, meaning)
		if len(fields) != int(mode) {
			t.Fatalf("mode %v: %v", mode, fields)
		}
		for _, field := range fields {
			if field.Number != "-" {
				t.Fatalf("invented missing reading: %+v", field)
			}
		}
	}
	if fields := LayoutFields(source, DisplayConfig{Mode: LayoutAuto}, meaning); len(fields) != 2 || fields[1].Role != Power {
		t.Fatal(fields)
	}
}

// scriptedInstrument exercises the real transport without contacting hardware.
type scriptedInstrument struct {
	mu         sync.Mutex
	replies    map[string]string
	counts     map[string]int
	unexpected chan string
	workers    sync.WaitGroup
}

func (s *scriptedInstrument) dial(context.Context, string) (*meter.Client, error) {
	a, b := net.Pipe()
	s.workers.Add(1)
	go func() {
		defer s.workers.Done()
		defer b.Close()
		r := bufio.NewReader(b)
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			query := strings.TrimSpace(line)
			s.mu.Lock()
			s.counts[query]++
			reply, ok := s.replies[query]
			s.mu.Unlock()
			if !ok {
				select {
				case s.unexpected <- query:
				default:
				}
				return
			}
			if reply == "" {
				continue
			}
			if _, err = fmt.Fprintln(b, reply); err != nil {
				return
			}
		}
	}()
	return meter.FromConn(a), nil
}
func (s *scriptedInstrument) count(query string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.counts[query]
}
func testManualEngine(t *testing.T, config DisplayConfig, calculation string, on bool, second, math string) (*Engine, *scriptedInstrument, <-chan Snapshot) {
	t.Helper()
	active := "0"
	if on {
		active = "1"
	}
	s := &scriptedInstrument{counts: map[string]int{}, unexpected: make(chan string, 10), replies: map[string]string{
		"*IDN?": "HAMEG,HMC8012,FIXTURE,01.400", "SENS:FUNC?": "VOLT", "CONF?": "VOLT,40", "CALC:FUNC?": calculation, "CALC:STAT?": active,
		"SENS:ADCR?": "SLOW", "SENS:VOLT:RANG?": "40", "SENS:CURR:RANG?": "0.2",
		"FETC?": "6.0", "FETC2?": second, "CALC:POW?": math,
		"CALC:AVER:AVER?": math, "CALC:AVER:MIN?": math, "CALC:AVER:MAX?": math, "CALC:AVER:COUN?": math,
	}}
	output := make(chan Snapshot, 128)
	e := NewEngine(func(snapshot Snapshot) {
		select {
		case output <- snapshot:
		default:
		}
	})
	e.primaryDial = s.dial
	e.secondaryDial = func(context.Context, string) (*meter.Client, error) {
		select {
		case s.unexpected <- "extra socket":
		default:
		}
		return nil, fmt.Errorf("forbidden")
	}
	e.optionalTimeout = 25 * time.Millisecond
	e.optionalBackoff = time.Hour
	e.SetDisplayConfig(config)
	ctx := e.begin()
	done := make(chan struct{})
	go func() { defer close(done); e.run(ctx, "fixture:5025") }()
	t.Cleanup(func() {
		e.Stop()
		<-done
		s.workers.Wait()
		select {
		case query := <-s.unexpected:
			t.Errorf("unexpected query: %s", query)
		default:
		}
	})
	return e, s, output
}
func nextReading(t *testing.T, output <-chan Snapshot) Snapshot {
	t.Helper()
	timeout := time.After(2 * time.Second)
	for {
		select {
		case s := <-output:
			if s.Connected && !s.Updated.IsZero() {
				return s
			}
		case <-timeout:
			t.Fatal("no primary reading")
			return Snapshot{}
		}
	}
}
func TestManualReadPlans(t *testing.T) {
	for _, mode := range []LayoutMode{LayoutOne, LayoutTwo, LayoutThree} {
		for _, source := range []MeasSource{MeasPower, MeasStatistics} {
			_, server, output := testManualEngine(t, DisplayConfig{Mode: mode, Meas: source}, "NULL", false, "0.02", "-1")
			snapshot := nextReading(t, output)
			if len(snapshot.Fields) != int(mode) {
				t.Fatalf("wrong row count: %+v", snapshot.Fields)
			}
			if mode == LayoutOne && server.count("FETC2?") != 0 {
				t.Fatal("secondary polled in one-line mode")
			}
			for _, query := range []string{"CALC:POW?", "CALC:AVER:AVER?", "CALC:AVER:MIN?", "CALC:AVER:MAX?", "CALC:AVER:COUN?"} {
				if server.count(query) != 0 {
					t.Fatalf("local calculation queried hardware: %s", query)
				}
			}
			if mode == LayoutThree && source == MeasStatistics {
				field := snapshot.Fields[2]
				if !field.Grid || field.Cells[0].Number != "6.00000" || field.Cells[3].Number != "1" {
					t.Fatalf("local statistics missing: %+v", field)
				}
			}
		}
	}
}
func TestMissingOptionalReplyKeepsPrimaryAliveAndBacksOff(t *testing.T) {
	e, s, output := testManualEngine(t, DisplayConfig{Mode: LayoutTwo, Meas: MeasPower}, "NULL", false, "", "")
	for i := 0; i < 5; i++ {
		snapshot := nextReading(t, output)
		fields := LayoutFields(snapshot.Fields, e.DisplayConfig(), snapshot.Meaning)
		if fields[0].Number == "-" || fields[1].Number != "-" {
			t.Fatalf("bad timeout recovery: %+v", fields)
		}
	}
	if s.count("FETC2?") != 1 || s.count("FETC?") < 5 || s.count("*IDN?") < 2 {
		t.Fatalf("no cooldown/reconnect: second=%d primary=%d connects=%d", s.count("FETC2?"), s.count("FETC?"), s.count("*IDN?"))
	}
}
func TestUnavailablePowerIsNotDisplayedAsMinusOne(t *testing.T) {
	e, _, output := testManualEngine(t, DisplayConfig{Mode: LayoutThree, Meas: MeasPower}, "POW", true, "0.02", "-1")
	s := nextReading(t, output)
	if fields := LayoutFields(s.Fields, e.DisplayConfig(), s.Meaning); fields[2].Number != "-" {
		t.Fatal(fields)
	}
}

func TestMissingMathReplyLeavesSecondAndPrimaryLive(t *testing.T) {
	e, s, output := testManualEngine(t, DisplayConfig{Mode: LayoutThree, Meas: MeasPower}, "POW", true, "0.02", "")
	for i := 0; i < 5; i++ {
		snapshot := nextReading(t, output)
		fields := LayoutFields(snapshot.Fields, e.DisplayConfig(), snapshot.Meaning)
		if !snapshot.SecondaryAvailable || fields[0].Number == "-" || fields[1].Number == "-" || fields[2].Number != "-" {
			t.Fatalf("bad missing math: %+v", fields)
		}
	}
	if s.count("CALC:POW?") != 0 {
		t.Fatal("local power must not query device math")
	}
}

func TestLateOptionalReplyCannotBecomePrimaryReading(t *testing.T) {
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	c := meter.FromConn(a)
	e := NewEngine(func(Snapshot) {})
	e.optionalTimeout = 5 * time.Millisecond
	done := make(chan error, 1)
	go func() {
		_, err := bufio.NewReader(b).ReadString('\n')
		if err == nil {
			time.Sleep(25 * time.Millisecond)
			_, err = fmt.Fprintln(b, "999.0")
		}
		done <- err
	}()
	if _, ok, err := e.readOptional(context.Background(), c, "FETC2?"); err == nil || ok {
		t.Fatal("missing reply accepted")
	}
	if value, err := c.Text("FETC?"); err == nil {
		t.Fatalf("reused poisoned stream: %q", value)
	}
	if err := <-done; err == nil {
		t.Fatal("late response was accepted on a discarded stream")
	}
}

func TestZeroPowerIsAValidReading(t *testing.T) {
	var calculation LocalMeas
	field := calculation.Evaluate(RawReading{Primary: 0, Secondary: .2, HasSecondary: true, State: meter.State{Function: "VOLT"}, Meaning: SecondaryMeaning{Unit: "A", Signal: "DC"}}, DisplayConfig{Mode: LayoutThree, Meas: MeasPower})
	if field.Number != "0.00000" || field.Unit != "W" {
		t.Fatalf("zero power treated as unavailable: %+v", field)
	}
}
