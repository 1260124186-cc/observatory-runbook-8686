package store

import (
	"context"
	"testing"

	"example.com/observatory-runbook/internal/model"
)

func storedObservation() model.Observation {
	return model.Observation{ID: "o", Exposures: []model.Exposure{{ID: "e1", Filter: "red", DurationMS: 5}, {ID: "e2", Filter: "blue", DurationMS: 6}}}
}

func TestFetchedObservationIsolation(t *testing.T) {
	data := New()
	o := storedObservation()
	if err := data.PutObservation(context.Background(), o); err != nil {
		t.Fatal(err)
	}
	got, err := data.GetObservation(context.Background(), o.ID)
	if err != nil {
		t.Fatal(err)
	}
	got.Exposures[0].Filter = "changed"
	again, err := data.GetObservation(context.Background(), o.ID)
	if err != nil {
		t.Fatal(err)
	}
	if again.Exposures[0].Filter != "red" {
		t.Fatalf("stored exposure was mutated: %+v", again.Exposures[0])
	}
}

func TestListObservationIsolation(t *testing.T) {
	data := New()
	o := storedObservation()
	if err := data.PutObservation(context.Background(), o); err != nil {
		t.Fatal(err)
	}
	listed := data.ListObservations(context.Background())
	listed[0].Exposures[1].Filter = "changed"
	again := data.ListObservations(context.Background())
	if again[0].Exposures[1].Filter != "blue" {
		t.Fatalf("listed exposure leaked into store: %+v", again[0].Exposures[1])
	}
}
