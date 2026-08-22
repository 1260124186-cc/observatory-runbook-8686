package archive

import (
	"context"
	"errors"
	"example.com/observatory-runbook/internal/catalog"
	"example.com/observatory-runbook/internal/model"
	"example.com/observatory-runbook/internal/store"
	"example.com/observatory-runbook/internal/telemetry"
	"testing"
)

func TestArchiveMissingInstrumentReturnsNotFound(t *testing.T) {
	data := store.New()
	c := catalog.New(data)
	if err := c.RegisterTarget(context.Background(), model.Target{ID: "t", Name: "Target", RA: 1, Dec: 2}); err != nil {
		t.Fatal(err)
	}
	o := model.Observation{ID: "missing-camera", TargetID: "t", InstrumentID: "absent-camera", State: model.StateCaptured, Exposures: []model.Exposure{{ID: "e", Filter: "red", DurationMS: 1, Checksum: "ok", Calibrated: true}}}
	if err := data.PutObservation(context.Background(), o); err != nil {
		t.Fatal(err)
	}
	_, err := New(data, c, telemetry.New()).Archive(context.Background(), o.ID)
	if !errors.Is(err, model.ErrNotFound) {
		t.Fatalf("error=%v", err)
	}
}
