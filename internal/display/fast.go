package display

import (
	"context"
	"errors"
	"math"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/tseiman/Multimeter-Mirror/internal/i18n"
	"github.com/tseiman/Multimeter-Mirror/internal/meter"
)

// Demo mode identifiers are independent of translated menu labels.
const (
	DemoPower      = "power"
	DemoSecondary  = "secondary"
	DemoVoltage    = "voltage"
	DemoCurrent    = "current"
	DemoDiode      = "diode"
	DemoContinuity = "continuity"
)

type measurementSignature struct {
	function, calculation             string
	calculationOn, frequencySecondary bool
}

type Snapshot struct {
	Epoch                               uint64
	Fields                              []Field
	Connected, Demo, SecondaryAvailable bool
	Identity, Status, Error             string
	Meaning                             SecondaryMeaning
	Updated                             time.Time
	Rate                                float64
	Range                               RangeReading
	MeasSource                          MeasSource
	PrimaryUnit                         string
	measurement                         measurementSignature
}
type Engine struct {
	epoch                            atomic.Uint64
	mu                               sync.Mutex
	cancel                           context.CancelFunc
	connection                       *meter.Client
	secondaryConnection              *meter.Client
	meaning                          SecondaryMeaning
	demoMode                         string
	update                           func(Snapshot)
	primaryDial                      func(context.Context, string) (*meter.Client, error)
	retryDelay                       time.Duration
	secondaryDial                    func(context.Context, string) (*meter.Client, error)
	address                          string
	isDemo                           bool
	showRange                        bool
	capturing                        atomic.Bool
	displayConfig                    DisplayConfig
	mathMu                           sync.Mutex
	localMeas                        LocalMeas
	optionalUntil                    map[string]time.Time
	optionalTimeout, optionalBackoff time.Duration
}

func NewEngine(update func(Snapshot)) *Engine {
	return &Engine{demoMode: DemoPower, update: update, secondaryDial: meter.Dial, primaryDial: meter.Dial, retryDelay: 3 * time.Second, displayConfig: (DisplayConfig{Meas: MeasPower}).Normalized(), optionalUntil: make(map[string]time.Time), optionalTimeout: 700 * time.Millisecond, optionalBackoff: 10 * time.Second}
}
func (e *Engine) Stop() {
	e.epoch.Add(1)
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.cancel != nil {
		e.cancel()
		e.cancel = nil
	}
	if e.connection != nil {
		_ = e.connection.Close()
		e.connection = nil
	}
	if e.secondaryConnection != nil {
		_ = e.secondaryConnection.Close()
		e.secondaryConnection = nil
	}
	e.meaning = SecondaryMeaning{}
	e.address = ""
	e.isDemo = false
	e.optionalUntil = make(map[string]time.Time)
	e.mathMu.Lock()
	e.localMeas.Reset()
	e.mathMu.Unlock()
}
func (e *Engine) SetRangeVisible(value bool) { e.mu.Lock(); e.showRange = value; e.mu.Unlock() }
func (e *Engine) rangeVisible() bool         { e.mu.Lock(); defer e.mu.Unlock(); return e.showRange }
func (e *Engine) SetMeaning(value SecondaryMeaning) error {
	if value.Unit != "" && !value.Valid() {
		return errors.New(i18n.T("Select a valid unit"))
	}
	e.mu.Lock()
	e.meaning = value
	e.mu.Unlock()
	return nil
}
func (e *Engine) Meaning() SecondaryMeaning { e.mu.Lock(); defer e.mu.Unlock(); return e.meaning }
func (e *Engine) SetDemoMode(value string)  { e.mu.Lock(); e.demoMode = value; e.mu.Unlock() }
func (e *Engine) Current(s Snapshot) bool   { return s.Epoch == e.epoch.Load() }
func (e *Engine) resetMeaning(ctx context.Context) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if ctx.Err() == nil && ctx.Value(epochKey{}).(uint64) == e.epoch.Load() {
		e.meaning = SecondaryMeaning{}
	}
}

type epochKey struct{}

func (e *Engine) begin() context.Context {
	e.Stop()
	ctx, cancel := context.WithCancel(context.WithValue(context.Background(), epochKey{}, e.epoch.Load()))
	e.mu.Lock()
	e.cancel = cancel
	e.mu.Unlock()
	return ctx
}
func (e *Engine) publish(ctx context.Context, s Snapshot) {
	if ctx.Err() == nil {
		s.Epoch = ctx.Value(epochKey{}).(uint64)
		e.update(s)
	}
}
func pause(ctx context.Context, delay time.Duration) bool {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

type secondCache struct {
	mu       sync.Mutex
	value    float64
	at       time.Time
	revision uint64
}

func (s *secondCache) get() (float64, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.value, !s.at.IsZero() && time.Since(s.at) < 1500*time.Millisecond
}
func (s *secondCache) invalidate()     { s.mu.Lock(); s.at = time.Time{}; s.revision++; s.mu.Unlock() }
func (s *secondCache) version() uint64 { s.mu.Lock(); defer s.mu.Unlock(); return s.revision }
func (s *secondCache) put(value float64, version uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if version == s.revision {
		s.value = value
		s.at = time.Now()
	}
}
func (s *secondCache) probe(ctx context.Context, address string, dial func(context.Context, string) (*meter.Client, error)) {
	var client *meter.Client
	var stopClose func() bool
	defer func() {
		if stopClose != nil {
			stopClose()
		}
		if client != nil {
			_ = client.Close()
		}
	}()
	for ctx.Err() == nil {
		version := s.version()
		var err error
		if client == nil {
			dialCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
			client, err = dial(dialCtx, address)
			cancel()
			if err == nil {
				active := client
				stopClose = context.AfterFunc(ctx, func() { _ = active.Close() })
			}
		}
		if err == nil {
			var text string
			text, err = client.TextTimeout("FETC2?", 700*time.Millisecond)
			if err == nil {
				var value float64
				value, err = meter.Number(text)
				if err == nil {
					s.put(value, version)
				}
			}
		}
		if err != nil {
			// Discard the whole optional stream on timeout. A late FETC2 reply
			// can never be mistaken for a primary response on the other socket.
			if client != nil {
				if stopClose != nil {
					stopClose()
					stopClose = nil
				}
				_ = client.Close()
				client = nil
			}
			s.invalidate()
			if !pause(ctx, 3*time.Second) {
				return
			}
		} else if !pause(ctx, 50*time.Millisecond) {
			return
		}
	}
}
func (e *Engine) Start(host, port string) {
	ctx := e.begin()
	address := net.JoinHostPort(host, port)
	e.mu.Lock()
	e.address = address
	e.mu.Unlock()
	go e.run(ctx, address)
}
func (e *Engine) run(ctx context.Context, address string) {
	snap := Snapshot{Status: i18n.T("Connecting …")}
	failures := 0
	preserveMeaning := false
	for ctx.Err() == nil {
		if !preserveMeaning {
			snap.Connected = false
			snap.Fields = nil
			snap.SecondaryAvailable = false
			snap.Status = i18n.T("Connecting …")
			e.publish(ctx, snap)
		}
		client, err := e.primaryDial(ctx, address)
		if err == nil {
			e.mu.Lock()
			if ctx.Err() != nil {
				e.mu.Unlock()
				_ = client.Close()
				return
			}
			e.connection = client
			e.mu.Unlock()
			keep := preserveMeaning
			preserveMeaning = false
			err = e.sessionWithMeaning(ctx, address, client, &snap, keep)
			_ = client.Close()
			e.mu.Lock()
			if e.connection == client {
				e.connection = nil
			}
			e.mu.Unlock()
		}
		if ctx.Err() != nil {
			return
		}
		var optional *optionalReadError
		if errors.As(err, &optional) {
			preserveMeaning = true
			continue
		}
		snap.Connected = false
		snap.Fields = nil
		snap.SecondaryAvailable = false
		if !snap.Updated.IsZero() {
			failures = 0
			snap.Updated = time.Time{}
		}
		failures++
		snap.Status = i18n.T("Disconnected · retrying")
		if failures >= 3 {
			snap.Status = i18n.T("Disconnected · connect in Settings")
		}
		if err != nil {
			snap.Error = err.Error()
		}
		e.publish(ctx, snap)
		if failures >= 3 {
			return
		}
		if !pause(ctx, e.retryDelay) {
			return
		}
	}
}
func read(c *meter.Client, q string) (float64, error) {
	text, err := c.TextTimeout(q, 2*time.Second)
	if err != nil {
		return 0, err
	}
	return meter.Number(text)
}
func (e *Engine) session(parent context.Context, address string, c *meter.Client, snap *Snapshot) error {
	return e.sessionWithMeaning(parent, address, c, snap, false)
}
func (e *Engine) sessionWithMeaning(parent context.Context, address string, c *meter.Client, snap *Snapshot, preserveMeaning bool) error {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	identity, err := c.TextTimeout("*IDN?", 2*time.Second)
	if err != nil {
		return err
	}
	if !strings.Contains(identity, "HMC8012") {
		return errors.New(i18n.T("No HMC8012 at this address"))
	}
	snap.Identity = identity
	snap.Connected = true
	snap.Error = ""
	snap.Status = "Live"
	if !preserveMeaning {
		e.resetMeaning(ctx)
	}
	var secondary secondCache
	var stopSecondary context.CancelFunc
	defer func() {
		if stopSecondary != nil {
			stopSecondary()
		}
	}()
	var state meter.State
	var nextMetadata time.Time
	var nextRange time.Time
	var secondFunction string
	var nextSecondRange time.Time
	var nextADC time.Time
	var rangeFormat bool
	rateStart := time.Now()
	samples := 0
	for ctx.Err() == nil {
		started := time.Now()
		if time.Now().After(nextMetadata) {
			fresh, err := meter.FetchStatus(c)
			if err != nil {
				return err
			}
			signature := measurementSignature{fresh.Function, fresh.Calculation, fresh.CalculationOn, fresh.FrequencySecondary}
			if snap.measurement != (measurementSignature{}) && snap.measurement != signature {
				e.resetMeaning(ctx)
				secondary.invalidate()
			}
			snap.measurement = signature
			if fresh.Function == state.Function {
				fresh.ADC = state.ADC
				fresh.Range = state.Range
				fresh.SecondRange = state.SecondRange
			} else {
				nextRange = time.Time{}
			}
			state = fresh
			nextMetadata = time.Now().Add(2 * time.Second)
		}
		config := e.DisplayConfig()
		wantProbe := config.Mode == LayoutAuto && !state.FrequencySecondary
		if wantProbe && stopSecondary == nil {
			var secondaryCtx context.Context
			secondaryCtx, stopSecondary = context.WithCancel(ctx)
			go secondary.probe(secondaryCtx, address, func(dialCtx context.Context, address string) (*meter.Client, error) {
				return e.dialSecondary(secondaryCtx, dialCtx, address)
			})
		} else if !wantProbe && stopSecondary != nil {
			stopSecondary()
			stopSecondary = nil
			secondary.invalidate()
		}
		if config.FormatByRange != rangeFormat {
			rangeFormat = config.FormatByRange
			state.ADC = ""
			state.SecondRange = 0
			nextADC = time.Time{}
			nextRange = time.Time{}
			nextSecondRange = time.Time{}
		}
		if rangeFormat && time.Now().After(nextADC) {
			adc, err := c.TextTimeout("SENS:ADCR?", 700*time.Millisecond)
			if err != nil {
				return err
			}
			state.ADC = meter.Unquote(adc)
			nextADC = time.Now().Add(2 * time.Second)
		}
		meaningForRange := e.Meaning()
		secondCandidate := SecondaryRangeFunction(state, meaningForRange)
		if config.Mode == LayoutOne || !rangeFormat {
			secondCandidate = ""
		}
		if secondCandidate != secondFunction {
			secondFunction = secondCandidate
			state.SecondRange = 0
			nextRange = time.Time{}
		}
		if (e.rangeVisible() || rangeFormat) && time.Now().After(nextRange) {
			switch state.Function {
			case "VOLT", "VOLT:AC", "CURR", "CURR:AC", "RES", "FRES", "CAP":
				upper, err := read(c, "SENS:"+state.Function+":RANG?")
				if err != nil {
					return err
				}
				state.Range = upper
			}
			nextRange = time.Now().Add(500 * time.Millisecond)
		}
		value, err := read(c, "FETC?")
		if err != nil {
			return err
		}
		fields := []Field{MainField(value, state)}
		meaning := e.Meaning()
		source := config.Meas
		if config.Mode == LayoutAuto {
			source = MeasPower
		}
		snap.MeasSource = source
		snap.PrimaryUnit = BaseUnit(state)
		second, available := secondary.get()
		// Publish the primary sample even if an optional request times out.
		optionalFailure := func(err error) error {
			if config.Mode == LayoutThree {
				fields = append(fields, e.evaluateMeas(RawReading{Primary: value, State: state, Meaning: meaning, At: time.Now()}, config))
			}
			snap.Fields = fields
			snap.Meaning = meaning
			snap.SecondaryAvailable = false
			for _, field := range fields {
				if field.Role == Secondary {
					snap.SecondaryAvailable = true
				}
			}
			snap.Updated = time.Now()
			snap.Range = RangeReading{}
			if e.rangeVisible() {
				snap.Range = MakeRange(value, state)
			}
			e.publish(ctx, *snap)
			return err
		}
		if secondFunction != "" && time.Now().After(nextSecondRange) {
			state.SecondRange = 0
			upper, ok, err := e.readOptional(ctx, c, "SENS:"+secondFunction+":RANG?")
			nextSecondRange = time.Now().Add(500 * time.Millisecond)
			if err != nil {
				return optionalFailure(err)
			}
			if ok {
				state.SecondRange = upper
			}
		}
		if config.Mode == LayoutOne {
			available = false
		}
		if config.Mode >= LayoutTwo || (config.Mode == LayoutAuto && state.FrequencySecondary) {
			second, available, err = e.readOptional(ctx, c, "FETC2?")
			if err != nil {
				return optionalFailure(err)
			}
		}
		if available {
			fields = append(fields, SecondFieldWithRange(second, meaning, state))
		}
		if config.Mode == LayoutThree {
			fields = append(fields, e.evaluateMeas(RawReading{Primary: value, Secondary: second, HasSecondary: available, State: state, Meaning: meaning, At: time.Now()}, config))
		}
		if config.Mode == LayoutAuto {
			if query := source.Query(state); query != "" {
				mathValue, ok, err := e.readOptional(ctx, c, query)
				if err != nil {
					return optionalFailure(err)
				}
				if ok && !(source == MeasPower && mathValue == -1) {
					fields = append(fields, source.Field(mathValue, state))
				}
			}
		}
		samples++
		if elapsed := time.Since(rateStart); elapsed >= time.Second {
			snap.Rate = float64(samples) / elapsed.Seconds()
			samples = 0
			rateStart = time.Now()
		}
		snap.Fields = fields
		snap.SecondaryAvailable = available
		snap.Meaning = meaning
		snap.Updated = time.Now()
		snap.Range = RangeReading{}
		if e.rangeVisible() {
			snap.Range = MakeRange(value, state)
		}
		e.publish(ctx, *snap)
		if !pause(ctx, max(5*time.Millisecond, 50*time.Millisecond-time.Since(started))) {
			return nil
		}
	}
	return nil
}
func (e *Engine) Demo() {
	ctx := e.begin()
	e.mu.Lock()
	e.isDemo = true
	e.mu.Unlock()
	go func() {
		began := time.Now()
		for ctx.Err() == nil {
			e.mu.Lock()
			mode := e.demoMode
			e.mu.Unlock()
			seconds := time.Since(began).Seconds()
			voltage := 6 + 0.002*math.Sin(seconds*1.1)
			current := 0.012 + 0.0005*math.Sin(seconds*0.8)
			state := meter.State{Function: "VOLT", Range: 40}
			value := voltage
			if mode == DemoCurrent {
				state.Function = "CURR"
				state.Range = 0.02
				value = current
			}
			if mode == DemoDiode {
				state.Function = "DIOD"
				value = 0.612 + 0.001*math.Sin(seconds)
			}
			if mode == DemoContinuity {
				state.Function = "CONT"
				value = 0.18 + 0.01*math.Sin(seconds)
			}
			fields := []Field{MainField(value, state)}
			meaning := e.Meaning()
			available := mode == DemoPower || mode == DemoSecondary
			if available {
				fields = append(fields, SecondField(current, meaning))
			}
			config := e.DisplayConfig()
			if config.Mode == LayoutThree {
				fields = append(fields, e.evaluateMeas(RawReading{Primary: value, Secondary: current, HasSecondary: available, State: state, Meaning: meaning, At: time.Now()}, config))
			} else if mode == DemoPower {
				fields = append(fields, PowerField(voltage*current))
			}
			rangeReading := RangeReading{}
			if e.rangeVisible() {
				rangeReading = MakeRange(value, state)
			}
			e.publish(ctx, Snapshot{Fields: fields, PrimaryUnit: BaseUnit(state), MeasSource: e.DisplayConfig().Meas, Connected: true, Demo: true, SecondaryAvailable: available, Meaning: meaning, Identity: i18n.T("Local demo · no instrument connection"), Status: "DEMO", Updated: time.Now(), Rate: 20, Range: rangeReading})
			if !pause(ctx, 50*time.Millisecond) {
				return
			}
		}
	}()
}

// Register optional connections too, so Stop closes every socket synchronously.
func (e *Engine) dialSecondary(ctx, dialCtx context.Context, address string) (*meter.Client, error) {
	client, err := e.secondaryDial(dialCtx, address)
	if err != nil {
		return nil, err
	}
	e.mu.Lock()
	if ctx.Err() != nil {
		e.mu.Unlock()
		_ = client.Close()
		return nil, ctx.Err()
	}
	e.secondaryConnection = client
	e.mu.Unlock()
	context.AfterFunc(ctx, func() {
		_ = client.Close()
		e.mu.Lock()
		if e.secondaryConnection == client {
			e.secondaryConnection = nil
		}
		e.mu.Unlock()
	})
	return client, nil
}
