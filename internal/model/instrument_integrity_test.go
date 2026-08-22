package model

import "testing"

func TestInstrumentValidationRejectsEmptyFilters(t *testing.T) {
    i := Instrument{ID:"empty", Name:"Empty", ApertureMM:100, Available:true}
    if err := i.Validate(); err == nil { t.Fatal("empty filters must be rejected") }
}
