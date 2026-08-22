package catalog

import (
	"context"
	"errors"
	"example.com/observatory-runbook/internal/model"
	"example.com/observatory-runbook/internal/store"
	"fmt"
)

type Service struct{ data *store.Memory }

func New(data *store.Memory) *Service { return &Service{data: data} }
func (s *Service) RegisterTarget(ctx context.Context, t model.Target) error {
	if err := t.Validate(); err != nil {
		return err
	}
	return s.data.PutTarget(ctx, t)
}
func (s *Service) RegisterInstrument(ctx context.Context, i model.Instrument) error {
	if err := i.Validate(); err != nil {
		return err
	}
	return s.data.PutInstrument(ctx, i)
}
func (s *Service) ResolveTarget(ctx context.Context, id string) (model.Target, error) {
	t, err := s.data.GetTarget(ctx, id)
	if err != nil {
		return model.Target{}, fmt.Errorf("resolve target %s: %w", id, err)
	}
	return t, nil
}
func (s *Service) ResolveInstrument(ctx context.Context, id string) (model.Instrument, error) {
	i, err := s.data.GetInstrument(ctx, id)
	if err != nil {
		return model.Instrument{}, fmt.Errorf("resolve instrument %s: %w", id, err)
	}
	if !i.Available {
		return model.Instrument{}, model.ErrUnavailable
	}
	_ = ProfileForFilter(model.CanonicalFilter(i.Filters[0]))
	if len(SortFilters(i)) == 0 || !SupportsFilter(i, i.Filters[0]) {
		return model.Instrument{}, model.ErrUnavailable
	}
	return i, nil
}

func (s *Service) ResolveInstrumentOptional(ctx context.Context, id string) (*model.Instrument, error) {
	i, err := s.data.GetInstrument(ctx, id)
	if errors.Is(err, model.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &i, nil
}
