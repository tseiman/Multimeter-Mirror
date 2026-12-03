package display

import (
	"context"
	"errors"
	"github.com/tseiman/Multimeter-Mirror/internal/i18n"
	"github.com/tseiman/Multimeter-Mirror/internal/meter"
	"time"
)

type optionalReadError struct{ cause error }

func (e *optionalReadError) Error() string { return e.cause.Error() }
func (e *optionalReadError) Unwrap() error { return e.cause }

// Missing optional replies require a new stream: late bytes must never be treated
// as primary readings. A per-query cooldown survives this internal reconnect.
func (e *Engine) readOptional(ctx context.Context, c *meter.Client, query string) (float64, bool, error) {
	if err := ctx.Err(); err != nil {
		return 0, false, err
	}
	e.mu.Lock()
	until := e.optionalUntil[query]
	e.mu.Unlock()
	if time.Now().Before(until) {
		return 0, false, nil
	}
	text, err := c.TextTimeout(query, e.optionalTimeout)
	if err != nil {
		e.blockOptional(ctx, query)
		_ = c.Close()
		return 0, false, &optionalReadError{cause: err}
	}
	value, err := meter.Number(text)
	if err != nil {
		e.blockOptional(ctx, query)
		return 0, false, nil
	}
	return value, true, nil
}
func (e *Engine) blockOptional(ctx context.Context, query string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if ctx.Err() == nil {
		e.optionalUntil[query] = time.Now().Add(e.optionalBackoff)
	}
}
func (e *Engine) SetDisplayConfig(value DisplayConfig) {
	value = value.Normalized()
	e.mu.Lock()
	previous := e.displayConfig
	e.mathMu.Lock()
	if value != previous {
		e.optionalUntil = make(map[string]time.Time)
	}
	e.displayConfig = value
	e.mu.Unlock()
	if (previous.Mode == LayoutThree) != (value.Mode == LayoutThree) {
		e.localMeas.Reset()
	}
	if (previous.Mode == LayoutThree && previous.Meas == MeasStatistics) != (value.Mode == LayoutThree && value.Meas == MeasStatistics) {
		e.localMeas.ResetStatistics()
		e.localMeas.statisticsActive = false
	}
	if value.Meas != MeasLogging {
		e.localMeas.StopLog()
	}
	e.mathMu.Unlock()
}
func (e *Engine) DisplayConfig() DisplayConfig {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.displayConfig
}
func (e *Engine) evaluateMeas(r RawReading, c DisplayConfig) Field {
	// Serialize selection changes with accumulation and discard in-flight old modes.
	e.mu.Lock()
	e.mathMu.Lock()
	current := e.displayConfig
	e.mu.Unlock()
	defer e.mathMu.Unlock()
	if c.Normalized() != current {
		return localField(c.Meas)
	}
	return e.localMeas.Evaluate(r, c)
}
func (e *Engine) ResetStatistics() {
	e.mathMu.Lock()
	defer e.mathMu.Unlock()
	e.localMeas.ResetStatistics()
}
func (e *Engine) StartLocalLog(dir string) error {
	c := e.DisplayConfig()
	if c.Mode != LayoutThree || c.Meas != MeasLogging {
		return errors.New(i18n.T("Select Man 3 and Logging first."))
	}
	e.mathMu.Lock()
	defer e.mathMu.Unlock()
	return e.localMeas.StartLog(dir)
}
func (e *Engine) StopLocalLog() (string, error) {
	e.mathMu.Lock()
	defer e.mathMu.Unlock()
	err := e.localMeas.StopLog()
	return e.localMeas.LogPath, err
}
func (e *Engine) Logging() bool {
	e.mathMu.Lock()
	defer e.mathMu.Unlock()
	return e.localMeas.Logging()
}
