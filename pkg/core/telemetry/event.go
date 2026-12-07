// Package telemetry provides bounded, concurrency-safe runtime event recording.
//
// Events intentionally contain operational dimensions only. Callers must not
// record credentials, authorization headers, raw client identifiers, raw
// rate-limit bucket keys, request bodies, or other sensitive payload data.
package telemetry

import (
	"errors"
	"strings"
	"time"
)

// Kind identifies the operational event represented by an Event.
type Kind string

const (
	KindRequest   Kind = "request"
	KindRateLimit Kind = "rate_limit"
	KindPolicy    Kind = "policy"
	KindShadow    Kind = "shadow"
	KindBackend   Kind = "backend"
)

var ErrInvalidEventKind = errors.New("telemetry event kind is required")

// Event is a low-cardinality operational observation. Service and Route should
// be stable configuration identifiers, not values copied from untrusted input.
type Event struct {
	At         time.Time     `json:"at"`
	Kind       Kind          `json:"kind"`
	Service    string        `json:"service,omitempty"`
	Route      string        `json:"route,omitempty"`
	Outcome    string        `json:"outcome,omitempty"`
	Reason     string        `json:"reason,omitempty"`
	StatusCode int           `json:"status_code,omitempty"`
	Duration   time.Duration `json:"duration,omitempty"`
	Value      int64         `json:"value,omitempty"`
}

func (e Event) normalized(now time.Time) (Event, error) {
	e.Kind = Kind(strings.TrimSpace(string(e.Kind)))
	if e.Kind == "" {
		return Event{}, ErrInvalidEventKind
	}
	if e.At.IsZero() {
		e.At = now
	} else {
		e.At = e.At.UTC()
	}
	e.Service = strings.TrimSpace(e.Service)
	e.Route = strings.TrimSpace(e.Route)
	e.Outcome = strings.TrimSpace(e.Outcome)
	e.Reason = strings.TrimSpace(e.Reason)
	if e.Duration < 0 {
		e.Duration = 0
	}
	return e, nil
}
