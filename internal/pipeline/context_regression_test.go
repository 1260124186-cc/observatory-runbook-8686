package pipeline

import (
	"context"
	"testing"
)

func TestCanceledContextDoesNotAdvanceProgress(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	progress := NewProgress(1)
	progress.MarkContext(ctx)
	if progress.Done() {
		t.Fatalf("canceled work was counted as complete: %s", progress.String())
	}
}
