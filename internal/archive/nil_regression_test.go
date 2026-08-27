package archive

import (
	"context"
	"errors"
	"example.com/observatory-runbook/internal/catalog"
	"example.com/observatory-runbook/internal/model"
	"example.com/observatory-runbook/internal/store"
	"example.com/observatory-runbook/internal/telemetry"
	"testing"
	"time"
)

func TestArchiveMissingTargetReturnsNotFound(t *testing.T) {
	data := store.New()
	catalogue := catalog.New(data)
	if err := catalogue.RegisterInstrument(context.Background(), model.Instrument{ID: "cam", Name: "Camera", ApertureMM: 100, Filters: []string{"red"}, Available: true}); err != nil {
		t.Fatal(err)
	}
	o := model.Observation{ID: "missing-target", TargetID: "gone", InstrumentID: "cam", State: model.StateCaptured, WindowStart: time.Now().Add(-time.Hour), WindowEnd: time.Now().Add(time.Hour), Exposures: []model.Exposure{{ID: "e", Filter: "red", DurationMS: 1, Checksum: "ok", Calibrated: true, Quality: "good"}}}
	if err := data.PutObservation(context.Background(), o); err != nil {
		t.Fatal(err)
	}
	_, err := New(data, catalogue, telemetry.New()).Archive(context.Background(), o.ID)
	if !errors.Is(err, model.ErrNotFound) {
		t.Fatalf("Archive error = %v, want not found", err)
	}
}
