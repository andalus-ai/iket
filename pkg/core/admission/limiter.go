package admission

import (
	"context"
	"sync"
)

type Rejection uint8

const (
	Accepted Rejection = iota
	RejectedCapacity
	RejectedDraining
)

// Limiter bounds in-flight work for one gateway process. It intentionally has
// no waiting queue: overload is rejected immediately rather than accumulating
// unbounded goroutines and request state.
type Limiter struct {
	mu       sync.Mutex
	limit    int
	inFlight int
	draining bool
	changed  chan struct{}
}

func NewLimiter(limit int) *Limiter {
	if limit <= 0 {
		limit = 1000
	}
	return &Limiter{limit: limit, changed: make(chan struct{})}
}

func (l *Limiter) TryAcquire() (func(), Rejection) {
	if l == nil {
		return func() {}, Accepted
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.draining {
		return nil, RejectedDraining
	}
	if l.inFlight >= l.limit {
		return nil, RejectedCapacity
	}
	l.inFlight++
	var once sync.Once
	return func() {
		once.Do(func() {
			l.mu.Lock()
			l.inFlight--
			l.signalLocked()
			l.mu.Unlock()
		})
	}, Accepted
}

func (l *Limiter) SetLimit(limit int) {
	if l == nil || limit <= 0 {
		return
	}
	l.mu.Lock()
	l.limit = limit
	l.signalLocked()
	l.mu.Unlock()
}

func (l *Limiter) BeginDrain() {
	if l == nil {
		return
	}
	l.mu.Lock()
	if !l.draining {
		l.draining = true
		l.signalLocked()
	}
	l.mu.Unlock()
}

func (l *Limiter) Wait(ctx context.Context) error {
	if l == nil {
		return nil
	}
	for {
		l.mu.Lock()
		if l.inFlight == 0 {
			l.mu.Unlock()
			return nil
		}
		changed := l.changed
		l.mu.Unlock()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-changed:
		}
	}
}

func (l *Limiter) Snapshot() (limit, inFlight int, draining bool) {
	if l == nil {
		return 0, 0, true
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.limit, l.inFlight, l.draining
}

func (l *Limiter) signalLocked() {
	close(l.changed)
	l.changed = make(chan struct{})
}
