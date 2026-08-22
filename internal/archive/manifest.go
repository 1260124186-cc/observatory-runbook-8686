package archive

import (
	"example.com/observatory-runbook/internal/model"
	"fmt"
	"strings"
)

// Describe returns a short, human-readable summary of the manifest. The
// exposure count is part of the summary so callers can spot a mismatch
// between the archive metadata and the observation's exposures at a glance.
func Describe(m *model.ArchiveManifest) string {
	if m == nil {
		return "no archive manifest"
	}
	return fmt.Sprintf("%s:%s:%d", m.ObservationID, strings.ToLower(m.TargetName), m.ExposureCount)
}

// IsComplete reports whether an archived observation carries a manifest whose
// metadata is internally consistent with the observation it belongs to. A
// manifest is considered complete only when it has a digest, its recorded
// exposure count matches the actual number of exposures on the observation,
// and the digest recomputed from the stored manifest fields matches the
// digest stored on the manifest. This prevents a stale or tampered manifest
// from being treated as a valid archive.
func IsComplete(o model.Observation) bool {
	if o.Manifest == nil {
		return false
	}
	m := o.Manifest
	if m.Digest == "" {
		return false
	}
	if m.ObservationID != o.ID {
		return false
	}
	if m.ExposureCount != len(o.Exposures) {
		return false
	}
	return model.ManifestDigest(*m) == m.Digest
}
