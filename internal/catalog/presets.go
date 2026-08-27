package catalog

import (
	"context"
	"example.com/observatory-runbook/internal/model"
)

func (s *Service) Seed(ctx context.Context) error {
	if err := s.RegisterTarget(ctx, model.Target{ID: "m31", Name: "Andromeda", RA: 10.684, Dec: 41.269, Tags: []string{"galaxy"}}); err != nil {
		return err
	}
	return s.RegisterInstrument(ctx, model.Instrument{ID: "cam-wide", Name: "Wide Field Camera", ApertureMM: 400, Filters: []string{"luminance", "red", "blue"}, Available: true})
}
