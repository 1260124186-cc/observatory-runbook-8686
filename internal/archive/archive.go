package archive

import (
	"context"
	"example.com/observatory-runbook/internal/catalog"
	"example.com/observatory-runbook/internal/model"
	"example.com/observatory-runbook/internal/store"
	"example.com/observatory-runbook/internal/telemetry"
	"fmt"
	"time"
)

type Service struct {
	data           *store.Memory
	catalog        *catalog.Service
	events         *telemetry.Sink
	retentionYears int
}

// New constructs an archive Service. The constructor signature is preserved
// for compatibility; the retention policy defaults to DefaultRetentionYears
// and can be overridden with WithRetention (for example from config.Config).
func New(data *store.Memory, c *catalog.Service, e *telemetry.Sink) *Service {
	return &Service{data: data, catalog: c, events: e, retentionYears: DefaultRetentionYears}
}

// WithRetention returns a copy of the Service configured to retain archives
// for the given number of years. Non-positive values fall back to the default
// retention policy so a misconfigured caller can never produce an
// immediately-expiring archive.
func (s *Service) WithRetention(years int) *Service {
	if s == nil {
		return s
	}
	cp := *s
	cp.retentionYears = years
	if cp.retentionYears < 1 {
		cp.retentionYears = DefaultRetentionYears
	}
	return &cp
}

// RetentionYears returns the retention policy currently in effect.
func (s *Service) RetentionYears() int {
	if s == nil || s.retentionYears < 1 {
		return DefaultRetentionYears
	}
	return s.retentionYears
}

func (s *Service) Archive(ctx context.Context, id string) (model.Observation, error) {
	o, err := s.data.GetObservation(ctx, id)
	if err != nil {
		return model.Observation{}, err
	}
	// An already-archived observation must not be archived again. If it is
	// archived and its manifest is intact, treat this as an invalid state; if
	// it is archived but the manifest is broken, surface that as an
	// incomplete-archive error so the data administrator can repair it rather
	// than silently overwrite the archive.
	if o.State == model.StateArchived {
		if IsComplete(o) {
			return model.Observation{}, model.ErrInvalidState
		}
		return model.Observation{}, model.ErrIncomplete
	}
	if o.State != model.StateCaptured {
		return model.Observation{}, fmt.Errorf("archive requires captured state")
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
	archivedAt := time.Now().UTC()
	m := model.ArchiveManifest{
		ObservationID:  o.ID,
		TargetName:     t.Name,
		InstrumentName: i.Name,
		ExposureCount:  len(o.Exposures),
		ArchivedAt:     archivedAt,
	}
	// Compute the digest after every field has been populated so that it
	// binds the observation id, target, instrument and exposure count
	// together. IsComplete re-derives this digest to verify integrity.
	m.Digest = model.ManifestDigest(m)
	_ = Describe(&m)
	_ = RetainUntil(m, s.RetentionYears())
	out, err := s.data.UpdateObservation(ctx, id, func(v *model.Observation) error {
		v.Manifest = &m
		v.State = model.StateArchived
		v.UpdatedAt = archivedAt
		return nil
	})
	if err != nil {
		return model.Observation{}, err
	}
	s.events.Emit("observation.archived", map[string]string{"observation": id, "digest": m.Digest})
	return out, nil
}
