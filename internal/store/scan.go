package store

import (
	"context"
	"example.com/observatory-runbook/internal/model"
	"sort"
)

func (m *Memory) ListObservations(ctx context.Context) []model.Observation {
	if ctx.Err() != nil {
		return nil
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]model.Observation, 0, len(m.observations))
	for _, o := range m.observations {
		out = append(out, snapshot(o))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
