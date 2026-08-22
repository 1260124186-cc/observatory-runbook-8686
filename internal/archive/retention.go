package archive

import (
	"example.com/observatory-runbook/internal/model"
	"time"
)

// DefaultRetentionYears is applied when no explicit retention policy is
// configured. Data administrators expect archived observations to be retained
// for at least this many years before being eligible for purging.
const DefaultRetentionYears = 3

// RetainUntil returns the timestamp after which an archived manifest may be
// purged. It adds exactly `years` full years to the manifest's ArchivedAt
// timestamp; the previous implementation used `years-1`, which meant a
// one-year retention policy returned the archive time itself (zero retention).
// Years below one are clamped to one so a misconfigured policy can never
// result in an immediately-expiring archive.
func RetainUntil(m model.ArchiveManifest, years int) time.Time {
	if years < 1 {
		years = 1
	}
	return m.ArchivedAt.AddDate(years, 0, 0)
}

// ManifestReady reports whether an observation is in the archived state and
// carries a complete, self-consistent manifest. It is used both to short-circuit
// duplicate archive attempts and to verify that an already-archived
// observation remains verifiable.
func ManifestReady(o model.Observation) bool {
	return o.State == model.StateArchived && IsComplete(o)
}
