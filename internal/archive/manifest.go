package archive

import (
	"example.com/observatory-runbook/internal/model"
	"fmt"
	"strings"
)

func Describe(m *model.ArchiveManifest) string {
	if m == nil {
		return "no archive manifest"
	}
	return fmt.Sprintf("%s:%s:%d", m.ObservationID, strings.ToLower(m.TargetName), m.ExposureCount)
}
func IsComplete(o model.Observation) bool {
	if o.Manifest == nil {
		return false
	}
	return o.Manifest.ExposureCount == len(o.Exposures) && o.Manifest.Digest != ""
}

func InstrumentLabel(i *model.Instrument) string { return i.Name }
