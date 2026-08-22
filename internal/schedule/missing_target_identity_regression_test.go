package schedule

import (
	"context"
	"errors"
	"example.com/observatory-runbook/internal/catalog"
	"example.com/observatory-runbook/internal/model"
	"example.com/observatory-runbook/internal/store"
	"testing"
	"time"
)

func TestSchedulePreservesMissingTargetCause(t *testing.T) {
	data := store.New()
	c := catalog.New(data)
	if err := c.RegisterInstrument(context.Background(), model.Instrument{ID: "cam", Name: "Camera", ApertureMM: 200, Filters: []string{"red"}, Available: true}); err != nil {
		t.Fatal(err)
	}
	_, err := New(data, c).Create(context.Background(), model.Observation{ID: "missing-target", TargetID: "absent", InstrumentID: "cam", WindowStart: time.Now().Add(-time.Hour), WindowEnd: time.Now().Add(time.Hour), Exposures: []model.Exposure{{Filter: "red", DurationMS: 1}}})
	if !errors.Is(err, model.ErrNotFound) {
		t.Fatalf("error=%v", err)
	}
}
