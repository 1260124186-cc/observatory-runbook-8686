package model

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

func ExposureID(observationID string, index int, filter string) string {
	return fmt.Sprintf("%s-%02d-%s", observationID, index, CanonicalFilter(strings.ToLower(filter)))
}
func ExposureChecksum(observationID, filter string, duration int) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s:%s:%d", observationID, filter, duration)))
	return hex.EncodeToString(sum[:8])
}
func ManifestDigest(m ArchiveManifest) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s|%s|%s|%d", m.ObservationID, m.TargetName, m.InstrumentName, m.ExposureCount)))
	return hex.EncodeToString(sum[:])
}
