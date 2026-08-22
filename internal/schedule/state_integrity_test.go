package schedule
import("context";"errors";"testing";"example.com/observatory-runbook/internal/catalog";"example.com/observatory-runbook/internal/model";"example.com/observatory-runbook/internal/store")
func TestArchivedTransitionRejected(t *testing.T){d:=store.New(); c:=catalog.New(d); o:=model.Observation{ID:"o",TargetID:"t",InstrumentID:"i",State:model.StateArchived}; _=d.PutObservation(context.Background(),o); _,err:=New(d,c).Transition(context.Background(),o.ID,model.StateReady); if !errors.Is(err,model.ErrInvalidState){t.Fatalf("err=%v",err)} }
