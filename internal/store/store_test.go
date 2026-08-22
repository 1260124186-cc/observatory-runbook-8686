package store

import (
	"context"
	"example.com/observatory-runbook/internal/model"
	"testing"
)

func TestMemoryStore(t *testing.T) {
	m := New()
	o := model.Observation{ID: "x", State: model.StatePlanned}
	if err := m.PutObservation(context.Background(), o); err != nil {
		t.Fatal(err)
	}
	got, err := m.GetObservation(context.Background(), "x")
	if err != nil || got.ID != "x" {
		t.Fatal(got, err)
	}
}
