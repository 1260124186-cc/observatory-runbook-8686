package pipeline

import (
	"context"
	"example.com/observatory-runbook/internal/model"
	"fmt"
)

func QualityGate(ctx context.Context, exposures []model.Exposure) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(exposures) == 0 {
		return fmt.Errorf("quality gate needs exposures")
	}
	for _, e := range exposures {
		if !e.Calibrated || e.Quality != "good" {
			return fmt.Errorf("exposure %s failed quality gate", e.ID)
		}
	}
	return nil
}
