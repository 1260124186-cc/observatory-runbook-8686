package archive

import (
	"context"
	"example.com/observatory-runbook/internal/catalog"
	"example.com/observatory-runbook/internal/model"
	"example.com/observatory-runbook/internal/pipeline"
	"example.com/observatory-runbook/internal/schedule"
	"example.com/observatory-runbook/internal/store"
	"example.com/observatory-runbook/internal/telemetry"
	"testing"
	"time"
)

func TestArchiveComplete(t *testing.T) {
	d := store.New()
	c := catalog.New(d)
	_ = c.Seed(context.Background())
	s := schedule.New(d, c)
	o, _ := s.Create(context.Background(), model.Observation{ID: "a", TargetID: "m31", InstrumentID: "cam-wide", WindowStart: time.Now().Add(-time.Hour), WindowEnd: time.Now().Add(time.Hour), Exposures: []model.Exposure{{Filter: "red", DurationMS: 1}}})
	_, _ = s.Transition(context.Background(), o.ID, model.StateReady)
	p := pipelineForTest(d)
	_, _ = p.Execute(context.Background(), o.ID)
	a := New(d, c, telemetry.New())
	got, err := a.Archive(context.Background(), o.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !IsComplete(got) {
		t.Fatal("incomplete")
	}
}
func pipelineForTest(d *store.Memory) *pipeline.Service {
	return pipeline.New(d, telemetry.New(), 1, time.Millisecond)
}
