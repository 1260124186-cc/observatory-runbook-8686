package model

import "testing"

func TestObservationCloneOwnsExposureSlice(t *testing.T) {
	original := Observation{Exposures: []Exposure{{ID: "e", Filter: "red", DurationMS: 1}}}
	clone := original.Clone()
	clone.Exposures[0].Filter = "blue"
	if original.Exposures[0].Filter != "red" {
		t.Fatalf("clone mutated original exposure: %+v", original.Exposures[0])
	}
}
