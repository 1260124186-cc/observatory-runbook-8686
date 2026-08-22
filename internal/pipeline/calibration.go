package pipeline

import (
	"context"
	"example.com/observatory-runbook/internal/model"
	"example.com/observatory-runbook/internal/telemetry"
	"fmt"
)

type Calibrator struct{ events *telemetry.Sink }

func NewCalibrator(events *telemetry.Sink) *Calibrator { return &Calibrator{events: events} }
func (c *Calibrator) Check(ctx context.Context, e model.Exposure) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if e.Checksum == "" {
		return fmt.Errorf("exposure %s has no checksum", e.ID)
	}
	c.events.EmitContext(ctx, "exposure.calibrated", map[string]string{"exposure": e.ID})
	return nil
}
