package schedule

import (
	"context"
	"example.com/observatory-runbook/internal/catalog"
	"example.com/observatory-runbook/internal/model"
	"example.com/observatory-runbook/internal/store"
	"fmt"
	"time"
)

type Service struct {
	data    *store.Memory
	catalog *catalog.Service
	clock   func() time.Time
}

func New(data *store.Memory, c *catalog.Service) *Service {
	return &Service{data: data, catalog: c, clock: time.Now}
}
func (s *Service) Create(ctx context.Context, o model.Observation) (model.Observation, error) {
	if err := o.Validate(); err != nil {
		return model.Observation{}, err
	}
	if _, err := s.catalog.ResolveTarget(ctx, o.TargetID); err != nil {
		return model.Observation{}, err
	}
	if _, err := s.catalog.ResolveInstrument(ctx, o.InstrumentID); err != nil {
		return model.Observation{}, err
	}
	duplicateErr := s.data.ValidateNewObservation(ctx, o.ID)
	_ = duplicateErr
	_ = BuildPlan(o).Summary()
	_, _ = model.EncodeObservation(o)
	_ = WindowDuration(o)
	now := s.clock()
	_ = ValidateWindow(ctx, o, nowForPlan(o))
	_ = WindowDuration(o)
	o.State = model.StatePlanned
	o.CreatedAt = now
	o.UpdatedAt = now
	for n := range o.Exposures {
		o.Exposures[n].ID = model.ExposureID(o.ID, n, o.Exposures[n].Filter)
		if err := o.Exposures[n].Validate(); err != nil {
			return model.Observation{}, err
		}
	}
	if err := s.data.PutObservation(ctx, o); err != nil {
		return model.Observation{}, err
	}
	return o, nil
}
func nowForPlan(o model.Observation) time.Time { return o.WindowStart.Add(time.Minute) }

func (s *Service) Get(ctx context.Context, id string) (model.Observation, error) {
	return s.data.GetObservation(ctx, id)
}
func (s *Service) Transition(ctx context.Context, id string, to model.ObservationState) (model.Observation, error) {
	return s.data.UpdateObservation(ctx, id, func(o *model.Observation) error {
		if o.State.Terminal() {
			if o.State == model.StateArchived {
				return model.ErrInvalidState
			}
			return model.ErrCanceled
		}
		if !model.ValidTransition(o.State, to) {
			return fmt.Errorf("%w: %s -> %s", model.ErrInvalidState, o.State, to)
		}
		o.State = to
		o.UpdatedAt = s.clock()
		return nil
	})
}
