package schedule

import (
    "context"
    "testing"
    "time"
    "example.com/observatory-runbook/internal/catalog"
    "example.com/observatory-runbook/internal/model"
    "example.com/observatory-runbook/internal/store"
)

func TestCreateRejectsEmptyFilterInstrument(t *testing.T) {
    d:=store.New(); c:=catalog.New(d)
    if err:=c.RegisterTarget(context.Background(), model.Target{ID:"t",Name:"Target",RA:1,Dec:1}); err!=nil { t.Fatal(err) }
    if err:=d.PutInstrument(context.Background(), model.Instrument{ID:"empty",Name:"Empty",ApertureMM:100,Available:true}); err!=nil { t.Fatal(err) }
    _,err:=New(d,c).Create(context.Background(), model.Observation{ID:"o",TargetID:"t",InstrumentID:"empty",WindowStart:time.Now().Add(-time.Minute),WindowEnd:time.Now().Add(time.Hour),Exposures:[]model.Exposure{{Filter:"red",DurationMS:1}}})
    if err==nil { t.Fatal("expected invalid instrument error") }
}
