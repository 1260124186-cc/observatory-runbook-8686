package app

import (
	"example.com/observatory-runbook/internal/telemetry"
	"fmt"
)

func Diagnostics(events *telemetry.Sink) string {
	items := events.Snapshot()
	if len(items) == 0 {
		return "no events"
	}
	last, _ := events.Last(items[len(items)-1].Name)
	return fmt.Sprintf("events=%d last=%s", len(items), last.Name)
}
