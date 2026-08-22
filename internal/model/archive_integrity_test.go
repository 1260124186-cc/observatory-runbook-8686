package model
import "testing"
func TestManifestDigestIncludesExposureCount(t *testing.T){a:=ManifestDigest(ArchiveManifest{ObservationID:"o",TargetName:"t",InstrumentName:"i",ExposureCount:1}); b:=ManifestDigest(ArchiveManifest{ObservationID:"o",TargetName:"t",InstrumentName:"i",ExposureCount:2}); if a==b{t.Fatal("digest must include exposure count")} }
