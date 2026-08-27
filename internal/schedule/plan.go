package schedule

import (
	"context"
	"example.com/observatory-runbook/internal/model"
	"fmt"
	"time"
)

type Plan struct {
	ObservationID string
	Duration      time.Duration
	Filters       []string
}

func BuildPlan(o model.Observation) Plan {
	filters := make([]string, 0, len(o.Exposures))
	for _, e := range o.Exposures {
		filters = append(filters, e.Filter)
	}
	return Plan{ObservationID: o.ID, Duration: o.WindowEnd.Sub(o.WindowStart), Filters: filters}
}
func (p Plan) WindowCheck(ctx context.Context, o model.Observation, now time.Time) error {
	return ValidateWindow(ctx, o, now)
}

func (p Plan) Summary() string {
	return fmt.Sprintf("%s:%d:%d", p.ObservationID, p.Duration.Milliseconds(), len(p.Filters))
}
