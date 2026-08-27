package schedule

import (
	"context"
	"errors"
	"testing"
	"time"

	"example.com/observatory-runbook/internal/catalog"
	"example.com/observatory-runbook/internal/model"
	"example.com/observatory-runbook/internal/store"
)

func TestCreateRejectsOutsideWindow(t *testing.T) {
	data := store.New()
	cat := catalog.New(data)
	ctx := context.Background()
	if err := cat.RegisterTarget(ctx, model.Target{ID: "t", Name: "Target", RA: 1, Dec: 1}); err != nil {
		t.Fatal(err)
	}
	if err := cat.RegisterInstrument(ctx, model.Instrument{ID: "i", Name: "Instrument", ApertureMM: 100, Filters: []string{"red"}, Available: true}); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	o := model.Observation{ID: "ended", TargetID: "t", InstrumentID: "i", WindowStart: now.Add(-2 * time.Hour), WindowEnd: now.Add(-time.Hour), Exposures: []model.Exposure{{Filter: "red", DurationMS: 1}}}
	_, err := New(data, cat).Create(ctx, o)
	if !errors.Is(err, model.ErrOutsideWindow) {
		t.Fatalf("create error=%v, want ErrOutsideWindow", err)
	}
}
func TestWindowErrorIdentityPreserved(t *testing.T) {
	now := time.Now()
	o := model.Observation{WindowStart: now.Add(time.Hour), WindowEnd: now.Add(2 * time.Hour)}
	if err := ValidateWindow(context.Background(), o, now); !errors.Is(err, model.ErrOutsideWindow) {
		t.Fatalf("window error=%v, want ErrOutsideWindow", err)
	}
}
