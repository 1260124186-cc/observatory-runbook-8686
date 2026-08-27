package pipeline

import (
	"context"
	"errors"
	"testing"
	"time"

	"example.com/observatory-runbook/internal/catalog"
	"example.com/observatory-runbook/internal/model"
	"example.com/observatory-runbook/internal/schedule"
	"example.com/observatory-runbook/internal/store"
	"example.com/observatory-runbook/internal/telemetry"
)

func TestExecuteHonorsCancellation(t *testing.T) {
	data := store.New()
	catalogue := catalog.New(data)
	if err := catalogue.Seed(context.Background()); err != nil {
		t.Fatal(err)
	}
	scheduler := schedule.New(data, catalogue)
	o, err := scheduler.Create(context.Background(), model.Observation{ID: "cancel-me", TargetID: "m31", InstrumentID: "cam-wide", WindowStart: time.Now().Add(-time.Hour), WindowEnd: time.Now().Add(time.Hour), Exposures: []model.Exposure{{Filter: "red", DurationMS: 5}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := scheduler.Transition(context.Background(), o.ID, model.StateReady); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	service := New(data, telemetry.New(), 1, time.Millisecond)
	if _, err := service.Execute(ctx, o.ID); !errors.Is(err, context.Canceled) {
		t.Fatalf("Execute error = %v, want context canceled", err)
	}
	got, err := data.GetObservation(context.Background(), o.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.State == model.StateCaptured {
		t.Fatalf("canceled observation unexpectedly captured: %#v", got)
	}
}
