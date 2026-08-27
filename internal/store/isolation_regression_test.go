package store

import (
	"context"
	"example.com/observatory-runbook/internal/model"
	"testing"
)

func TestStoredObservationIsolation(t *testing.T) {
	m := New()
	original := model.Observation{ID: "isolated", State: model.StateReady, Exposures: []model.Exposure{{ID: "e1", Filter: "red", DurationMS: 10}}}
	if err := m.PutObservation(context.Background(), original); err != nil {
		t.Fatal(err)
	}
	copyOfObservation, err := m.GetObservation(context.Background(), original.ID)
	if err != nil {
		t.Fatal(err)
	}
	copyOfObservation.State = model.StateArchived
	copyOfObservation.Exposures[0].Filter = "blue"
	fresh, err := m.GetObservation(context.Background(), original.ID)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.State != model.StateReady || fresh.Exposures[0].Filter != "red" {
		t.Fatalf("store leaked mutable state: %#v", fresh)
	}
}
