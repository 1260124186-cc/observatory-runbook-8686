package pipeline

import (
	"context"
	"testing"
	"time"

	"example.com/observatory-runbook/internal/model"
	"example.com/observatory-runbook/internal/store"
	"example.com/observatory-runbook/internal/telemetry"
)

func TestZeroWorkerExecutionReturnsInsteadOfBlocking(t *testing.T) {
	data := store.New()
	o := model.Observation{ID: "zero-workers", State: model.StateReady, Exposures: []model.Exposure{{ID: "e", Filter: "red", DurationMS: 1}}}
	if err := data.PutObservation(context.Background(), o); err != nil {
		t.Fatal(err)
	}
	service := New(data, telemetry.New(), 0, 0)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	finished := make(chan error, 1)
	go func() { _, err := service.Execute(ctx, o.ID); finished <- err }()
	select {
	case err := <-finished:
		if err == nil {
			t.Fatal("zero workers must be rejected instead of reporting a capture")
		}
	case <-time.After(300 * time.Millisecond):
		t.Fatal("execution blocked with zero workers")
	}
}
