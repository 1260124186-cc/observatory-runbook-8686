package schedule

import (
	"context"
	"example.com/observatory-runbook/internal/catalog"
	"example.com/observatory-runbook/internal/model"
	"example.com/observatory-runbook/internal/store"
	"testing"
	"time"
)

func TestCreateAndTransition(t *testing.T) {
	d := store.New()
	c := catalog.New(d)
	_ = c.Seed(context.Background())
	s := New(d, c)
	o, err := s.Create(context.Background(), model.Observation{ID: "obs", TargetID: "m31", InstrumentID: "cam-wide", WindowStart: time.Now().Add(-time.Hour), WindowEnd: time.Now().Add(time.Hour), Exposures: []model.Exposure{{Filter: "red", DurationMS: 100}}})
	if err != nil {
		t.Fatal(err)
	}
	if o.State != model.StatePlanned {
		t.Fatal(o.State)
	}
	if _, err = s.Transition(context.Background(), "obs", model.StateReady); err != nil {
		t.Fatal(err)
	}
}
