package schedule

import (
	"context"
	"example.com/observatory-runbook/internal/model"
	"fmt"
	"time"
)

func ValidateWindow(ctx context.Context, o model.Observation, now time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !model.WithinWindow(o, now) {
		return fmt.Errorf("%w: observation is outside its window", model.ErrOutsideWindow)
	}
	return nil
}
func WindowDuration(o model.Observation) time.Duration { return o.WindowEnd.Sub(o.WindowStart) }
