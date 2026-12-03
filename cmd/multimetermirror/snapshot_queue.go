package main

import (
	"github.com/tseiman/Multimeter-Mirror/internal/display"
	"sync"
)

// Keep one pending UI callback and replace its payload with the newest sample.
// A busy renderer must not build a queue of obsolete measurements.
type snapshotQueue struct {
	mu       sync.Mutex
	latest   display.Snapshot
	pending  bool
	dispatch func(func())
	apply    func(display.Snapshot)
}

func newSnapshotQueue(dispatch func(func()), apply func(display.Snapshot)) *snapshotQueue {
	return &snapshotQueue{dispatch: dispatch, apply: apply}
}
func (q *snapshotQueue) submit(snapshot display.Snapshot) {
	q.mu.Lock()
	q.latest = snapshot
	if q.pending {
		q.mu.Unlock()
		return
	}
	q.pending = true
	q.mu.Unlock()
	q.dispatch(func() {
		q.mu.Lock()
		latest := q.latest
		q.pending = false
		q.mu.Unlock()
		q.apply(latest)
	})
}
