package display

import (
	"context"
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
	defer e.mu.Unlock()
	if value != e.displayConfig {
		e.optionalUntil = make(map[string]time.Time)
	}
	e.displayConfig = value
}
func (e *Engine) DisplayConfig() DisplayConfig {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.displayConfig
}
