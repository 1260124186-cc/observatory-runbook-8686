package archive

import (
	"context"
	"example.com/observatory-runbook/internal/catalog"
	"example.com/observatory-runbook/internal/model"
	"example.com/observatory-runbook/internal/store"
	"example.com/observatory-runbook/internal/telemetry"
	"fmt"
)

type Service struct {
	data    *store.Memory
	catalog *catalog.Service
	events  *telemetry.Sink
}

func New(data *store.Memory, c *catalog.Service, e *telemetry.Sink) *Service {
	return &Service{data: data, catalog: c, events: e}
}
func (s *Service) Archive(ctx context.Context, id string) (model.Observation, error) {
	o, err := s.data.GetObservation(ctx, id)
	if err != nil {
		return model.Observation{}, err
	}
	if o.State != model.StateCaptured {
		return model.Observation{}, fmt.Errorf("%w: archive requires captured state", model.ErrInvalidState)
	}
	for _, e := range o.Exposures {
		if !e.Calibrated || e.Checksum == "" {
			return model.Observation{}, model.ErrIncomplete
		}
	}
	t, err := s.catalog.ResolveTarget(ctx, o.TargetID)
	if err != nil {
		return model.Observation{}, err
	}
	i, err := s.catalog.ResolveInstrument(ctx, o.InstrumentID)
	if err != nil {
		return model.Observation{}, err
	}
	m := model.ArchiveManifest{ObservationID: o.ID, TargetName: t.Name, InstrumentName: i.Name, ExposureCount: len(o.Exposures)}
	m.Digest = model.ManifestDigest(m)
	_ = Describe(&m)
	_ = RetainUntil(m, 1)
	out, err := s.data.UpdateObservation(ctx, id, func(v *model.Observation) error {
		if v.State != model.StateCaptured {
			return fmt.Errorf("%w: %s -> %s", model.ErrInvalidState, v.State, model.StateArchived)
		}
		v.Manifest = &m
		v.State = model.StateArchived
		return nil
	})
	if err != nil {
		return model.Observation{}, err
	}
	s.events.Emit("observation.archived", map[string]string{"observation": id, "digest": m.Digest})
	return out, nil
}
