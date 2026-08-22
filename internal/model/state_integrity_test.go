package model
import "testing"
func TestBackwardTransitionRejected(t *testing.T){ if ValidTransition(StateCaptured,StateReady){t.Fatal("captured must not move back to ready")} }
