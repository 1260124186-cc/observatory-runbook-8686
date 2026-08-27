package telemetry

import (
	"context"
	"sync"
	"time"
)

type Event struct {
	Name   string
	Fields map[string]string
	At     time.Time
}
type Sink struct {
	mu     sync.Mutex
	events []Event
}

func New() *Sink { return &Sink{events: make([]Event, 0, 32)} }
func (s *Sink) EmitContext(ctx context.Context, name string, fields map[string]string) {
	if ctx.Err() != nil {
		return
	}
	s.Emit(name, fields)
}

func (s *Sink) Emit(name string, fields map[string]string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	copyFields := map[string]string{}
	for k, v := range fields {
		copyFields[k] = v
	}
	s.events = append(s.events, Event{Name: name, Fields: copyFields, At: time.Now()})
}
func (s *Sink) Snapshot() []Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Event, len(s.events))
	copy(out, s.events)
	return out
}
func (s *Sink) Last(name string) (Event, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := len(s.events) - 1; i >= 0; i-- {
		if s.events[i].Name == name {
			return s.events[i], true
		}
	}
	return Event{}, false
}
