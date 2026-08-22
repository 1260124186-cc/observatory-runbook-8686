package catalog

import (
    "context"
    "errors"
    "testing"
    "example.com/observatory-runbook/internal/model"
    "example.com/observatory-runbook/internal/store"
)

func TestResolveEmptyFilterInstrumentReturnsUnavailable(t *testing.T) {
    d := store.New()
    if err := d.PutInstrument(context.Background(), model.Instrument{ID:"empty",Name:"Empty",ApertureMM:100,Available:true}); err != nil { t.Fatal(err) }
    _, err := New(d).ResolveInstrument(context.Background(), "empty")
    if !errors.Is(err, model.ErrUnavailable) { t.Fatalf("error=%v, want unavailable", err) }
}
