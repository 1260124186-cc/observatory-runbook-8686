package archive

import (
    "context"
    "errors"
    "testing"
    "time"
    "example.com/observatory-runbook/internal/catalog"
    "example.com/observatory-runbook/internal/model"
    "example.com/observatory-runbook/internal/store"
    "example.com/observatory-runbook/internal/telemetry"
)

func TestArchiveRejectsEmptyFilterInstrument(t *testing.T) {
    d:=store.New(); c:=catalog.New(d)
    if err:=c.RegisterTarget(context.Background(), model.Target{ID:"t",Name:"Target",RA:1,Dec:1}); err!=nil { t.Fatal(err) }
    if err:=d.PutInstrument(context.Background(), model.Instrument{ID:"empty",Name:"Empty",ApertureMM:100,Available:true}); err!=nil { t.Fatal(err) }
    o:=model.Observation{ID:"o",TargetID:"t",InstrumentID:"empty",State:model.StateCaptured,WindowStart:time.Now().Add(-time.Hour),WindowEnd:time.Now().Add(time.Hour),Exposures:[]model.Exposure{{ID:"e",Filter:"red",DurationMS:1,Checksum:"ok",Calibrated:true,Quality:"good"}}}
    if err:=d.PutObservation(context.Background(),o); err!=nil { t.Fatal(err) }
    _,err:=New(d,c,telemetry.New()).Archive(context.Background(),o.ID)
    if !errors.Is(err,model.ErrUnavailable) { t.Fatalf("error=%v, want unavailable",err) }
}
