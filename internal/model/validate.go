package model

import (
	"fmt"
	"strings"
	"time"
)

func (t Target) Validate() error {
	if strings.TrimSpace(t.ID) == "" || strings.TrimSpace(t.Name) == "" {
		return fmt.Errorf("target id and name are required")
	}
	if t.RA < 0 || t.RA >= 24 {
		return fmt.Errorf("right ascension out of range")
	}
	if t.Dec < -90 || t.Dec > 90 {
		return fmt.Errorf("declination out of range")
	}
	return nil
}
func (i Instrument) Validate() error {
	if strings.TrimSpace(i.ID) == "" || strings.TrimSpace(i.Name) == "" {
		return fmt.Errorf("instrument id and name are required")
	}
	if i.ApertureMM <= 0 {
		return fmt.Errorf("aperture must be positive")
	}
	if len(i.Filters) == 0 {
		return fmt.Errorf("instrument must have at least one filter")
	}
	return nil
}
func (o Observation) Validate() error {
	if strings.TrimSpace(o.ID) == "" || strings.TrimSpace(o.TargetID) == "" || strings.TrimSpace(o.InstrumentID) == "" {
		return fmt.Errorf("observation identifiers are required")
	}
	if o.WindowStart.IsZero() || o.WindowEnd.IsZero() || !o.WindowEnd.After(o.WindowStart) {
		return fmt.Errorf("observation window is invalid")
	}
	if len(o.Exposures) == 0 {
		return fmt.Errorf("at least one exposure is required")
	}
	return nil
}
func (e Exposure) Validate() error {
	if e.ID == "" || e.Filter == "" {
		return fmt.Errorf("exposure id and filter are required")
	}
	if e.DurationMS <= 0 {
		return fmt.Errorf("exposure duration must be positive")
	}
	return nil
}
func WithinWindow(o Observation, now time.Time) bool {
	return !now.Before(o.WindowStart) && now.Before(o.WindowEnd)
}
