package catalog

import (
	"context"
	"example.com/observatory-runbook/internal/model"
	"example.com/observatory-runbook/internal/store"
	"testing"
)

func TestCatalogValidation(t *testing.T) {
	s := New(store.New())
	if err := s.RegisterTarget(context.Background(), model.Target{ID: "x", Name: "x", RA: 30, Dec: 0}); err == nil {
		t.Fatal("expected invalid target")
	}
	if err := s.RegisterInstrument(context.Background(), model.Instrument{ID: "i", Name: "i", ApertureMM: 10, Filters: []string{"red"}, Available: true}); err != nil {
		t.Fatal(err)
	}
}
