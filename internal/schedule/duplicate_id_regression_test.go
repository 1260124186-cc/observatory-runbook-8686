package schedule

import (
	"context"
	"errors"
	"testing"
	"time"

	"example.com/observatory-runbook/internal/catalog"
	"example.com/observatory-runbook/internal/model"
	"example.com/observatory-runbook/internal/store"
)

func duplicateFixture(t *testing.T) (*Service, *store.Memory, model.Observation) {
	t.Helper()
	data := store.New()
	cat := catalog.New(data)
	if err := cat.RegisterTarget(context.Background(), model.Target{ID: "t", Name: "Target", RA: 1, Dec: 1}); err != nil {
		t.Fatal(err)
	}
	if err := cat.RegisterInstrument(context.Background(), model.Instrument{ID: "i", Name: "Instrument", ApertureMM: 100, Filters: []string{"red"}, Available: true}); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	return New(data, cat), data, model.Observation{ID: "same", TargetID: "t", InstrumentID: "i", WindowStart: now.Add(-time.Minute), WindowEnd: now.Add(time.Hour), Exposures: []model.Exposure{{Filter: "red", DurationMS: 1}}}
}

func TestDuplicateObservationIDIsRejected(t *testing.T) {
	svc, _, o := duplicateFixture(t)
	if _, err := svc.Create(context.Background(), o); err != nil {
		t.Fatal(err)
	}
	_, err := svc.Create(context.Background(), o)
	if !errors.Is(err, model.ErrConflict) {
		t.Fatalf("duplicate error=%v, want ErrConflict", err)
	}
}
func TestDuplicateObservationPreservesOriginal(t *testing.T) {
	svc, data, o := duplicateFixture(t)
	if _, err := svc.Create(context.Background(), o); err != nil {
		t.Fatal(err)
	}
	replacement := o
	replacement.Exposures = []model.Exposure{{Filter: "red", DurationMS: 99}}
	_, _ = svc.Create(context.Background(), replacement)
	stored, err := data.GetObservation(context.Background(), o.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Exposures[0].DurationMS != 1 {
		t.Fatalf("original was overwritten: %+v", stored.Exposures)
	}
}
