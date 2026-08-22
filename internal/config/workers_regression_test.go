package config

import "testing"

func TestZeroWorkersFallsBackToSafeDefault(t *testing.T) {
	t.Setenv("OBSERVATORY_WORKERS", "0")
	if got := Load().EffectiveWorkerCount(); got < 1 {
		t.Fatalf("effective workers=%d, want a positive fallback", got)
	}
}
