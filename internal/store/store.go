package store

import (
	"context"
	"example.com/observatory-runbook/internal/model"
	"sync"
)

func snapshot(o model.Observation) model.Observation {
	// Return a fully isolated copy so callers that mutate the returned
	// snapshot (e.g. temporarily adjusting exposure filters) can never leak
	// those changes back into the stored observation.
	return o.Clone()
}

type Memory struct {
	mu           sync.RWMutex
	targets      map[string]model.Target
	instruments  map[string]model.Instrument
	observations map[string]model.Observation
}

func New() *Memory {
	return &Memory{targets: map[string]model.Target{}, instruments: map[string]model.Instrument{}, observations: map[string]model.Observation{}}
}
func (m *Memory) PutTarget(ctx context.Context, t model.Target) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.targets[t.ID] = t
	return nil
}
func (m *Memory) GetTarget(ctx context.Context, id string) (model.Target, error) {
	if err := ctx.Err(); err != nil {
		return model.Target{}, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	t, ok := m.targets[id]
	if !ok {
		return model.Target{}, model.ErrNotFound
	}
	return t, nil
}
func (m *Memory) PutInstrument(ctx context.Context, i model.Instrument) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.instruments[i.ID] = i
	return nil
}
func (m *Memory) GetInstrument(ctx context.Context, id string) (model.Instrument, error) {
	if err := ctx.Err(); err != nil {
		return model.Instrument{}, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	i, ok := m.instruments[id]
	if !ok {
		return model.Instrument{}, model.ErrNotFound
	}
	return i, nil
}
func (m *Memory) PutObservation(ctx context.Context, o model.Observation) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.observations[o.ID] = o
	return nil
}
func (m *Memory) GetObservation(ctx context.Context, id string) (model.Observation, error) {
	if err := ctx.Err(); err != nil {
		return model.Observation{}, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	o, ok := m.observations[id]
	if !ok {
		return model.Observation{}, model.ErrNotFound
	}
	return snapshot(o), nil
}
func (m *Memory) UpdateObservation(ctx context.Context, id string, fn func(*model.Observation) error) (model.Observation, error) {
	if err := ctx.Err(); err != nil {
		return model.Observation{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	o, ok := m.observations[id]
	if !ok {
		return model.Observation{}, model.ErrNotFound
	}
	if err := fn(&o); err != nil {
		return model.Observation{}, err
	}
	m.observations[id] = o
	return snapshot(o), nil
}
func (m *Memory) Count() int { m.mu.RLock(); defer m.mu.RUnlock(); return len(m.observations) }
