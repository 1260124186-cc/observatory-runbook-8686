package model

import (
	"testing"
	"time"
)

func TestStateTransitions(t *testing.T) {
	if !ValidTransition(StatePlanned, StateReady) || ValidTransition(StateArchived, StateReady) {
		t.Fatal("unexpected transition")
	}
	o := Observation{Exposures: []Exposure{{ID: "a", Filter: "red"}}}
	if len(o.Clone().Exposures) != 1 {
		t.Fatal("clone")
	}
	if WithinWindow(o, time.Now()) {
		t.Fatal("zero window must be false")
	}
}
