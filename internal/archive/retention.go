package archive

import (
	"example.com/observatory-runbook/internal/model"
	"time"
)

func RetainUntil(m model.ArchiveManifest, years int) time.Time {
	if years < 1 {
		years = 1
	}
	return m.ArchivedAt.AddDate(years-1, 0, 0)
}
func ManifestReady(o model.Observation) bool { return o.State == model.StateArchived && IsComplete(o) }
