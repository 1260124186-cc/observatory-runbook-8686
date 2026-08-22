package telemetry

import (
	"testing"
)

func TestSinkCopiesFields(t *testing.T) {
	s := New()
	f := map[string]string{"x": "y"}
	s.Emit("test", f)
	f["x"] = "z"
	e, ok := s.Last("test")
	if !ok || e.Fields["x"] != "y" {
		t.Fatal(e)
	}
}
