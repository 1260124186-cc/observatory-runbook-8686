package archive

import (
	"context"
	"example.com/observatory-runbook/internal/catalog"
	"example.com/observatory-runbook/internal/model"
	"example.com/observatory-runbook/internal/store"
	"example.com/observatory-runbook/internal/telemetry"
	"testing"
	"time"
)

func TestArchiveRequiresCapturedState(t *testing.T) {
	d := store.New()
	c := catalog.New(d)
	_ = c.RegisterTarget(context.Background(), model.Target{ID: "t", Name: "Target", RA: 1, Dec: 1})
	_ = c.RegisterInstrument(context.Background(), model.Instrument{ID: "i", Name: "Instrument", ApertureMM: 100, Filters: []string{"red"}, Available: true})
	_ = d.PutObservation(context.Background(), model.Observation{ID: "o", TargetID: "t", InstrumentID: "i", State: model.StateReady, WindowStart: time.Now().Add(-time.Hour), WindowEnd: time.Now().Add(time.Hour), Exposures: []model.Exposure{{ID: "e", Filter: "red", DurationMS: 1, Checksum: "ok", Calibrated: true, Quality: "good"}}})
	if _, err := New(d, c, telemetry.New()).Archive(context.Background(), "o"); err == nil {
		t.Fatal("ready observation must not archive")
	}
}
