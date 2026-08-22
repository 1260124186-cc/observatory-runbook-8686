package pipeline

import (
	"context"
	"example.com/observatory-runbook/internal/catalog"
	"example.com/observatory-runbook/internal/model"
	"example.com/observatory-runbook/internal/schedule"
	"example.com/observatory-runbook/internal/store"
	"example.com/observatory-runbook/internal/telemetry"
	"testing"
	"time"
)

func TestExecuteObservation(t *testing.T) {
	d := store.New()
	e := telemetry.New()
	c := catalog.New(d)
	_ = c.Seed(context.Background())
	s := schedule.New(d, c)
	o, _ := s.Create(context.Background(), model.Observation{ID: "p", TargetID: "m31", InstrumentID: "cam-wide", WindowStart: time.Now().Add(-time.Hour), WindowEnd: time.Now().Add(time.Hour), Exposures: []model.Exposure{{Filter: "red", DurationMS: 1}, {Filter: "blue", DurationMS: 1}}})
	_, _ = s.Transition(context.Background(), o.ID, model.StateReady)
	p := New(d, e, 2, time.Millisecond)
	got, err := p.Execute(context.Background(), o.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.State != model.StateCaptured {
		t.Fatal(got.State)
	}
}
