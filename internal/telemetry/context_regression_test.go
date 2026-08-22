package telemetry

import (
	"context"
	"testing"
)

func TestCanceledContextDoesNotEmitEvent(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	sink := New()
	sink.EmitContext(ctx, "exposure.captured", map[string]string{"exposure": "e"})
	if got := len(sink.Snapshot()); got != 0 {
		t.Fatalf("events after cancellation=%d", got)
	}
}
