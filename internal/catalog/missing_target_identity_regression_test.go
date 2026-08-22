package catalog

import (
	"context"
	"errors"
	"example.com/observatory-runbook/internal/model"
	"example.com/observatory-runbook/internal/store"
	"testing"
)

func TestMissingTargetErrorIdentity(t *testing.T) {
	_, err := New(store.New()).ResolveTarget(context.Background(), "absent")
	if !errors.Is(err, model.ErrNotFound) {
		t.Fatalf("error=%v", err)
	}
}
