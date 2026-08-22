package catalog

import (
	"context"
	"errors"
	"example.com/observatory-runbook/internal/model"
	"example.com/observatory-runbook/internal/store"
	"testing"
)

func TestMissingInstrumentOptionalReturnsNotFound(t *testing.T) {
	_, err := New(store.New()).ResolveInstrumentOptional(context.Background(), "absent-camera")
	if !errors.Is(err, model.ErrNotFound) {
		t.Fatalf("error=%v", err)
	}
}
