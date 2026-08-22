package api

import (
	"bytes"
	"context"
	"encoding/json"
	"example.com/observatory-runbook/internal/archive"
	"example.com/observatory-runbook/internal/catalog"
	"example.com/observatory-runbook/internal/model"
	"example.com/observatory-runbook/internal/pipeline"
	"example.com/observatory-runbook/internal/schedule"
	"example.com/observatory-runbook/internal/store"
	"example.com/observatory-runbook/internal/telemetry"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestOutsideWindowRequestReturnsUnprocessableEntity(t *testing.T) {
	data := store.New()
	cat := catalog.New(data)
	ctx := context.Background()
	if err := cat.RegisterTarget(ctx, model.Target{ID: "t", Name: "Target", RA: 1, Dec: 1}); err != nil {
		t.Fatal(err)
	}
	if err := cat.RegisterInstrument(ctx, model.Instrument{ID: "i", Name: "Instrument", ApertureMM: 100, Filters: []string{"red"}, Available: true}); err != nil {
		t.Fatal(err)
	}
	events := telemetry.New()
	h := New(cat, schedule.New(data, cat), pipeline.New(data, events, 1, 0), archive.New(data, cat, events), &telemetry.Metrics{}).Handler()
	now := time.Now()
	o := model.Observation{ID: "ended", TargetID: "t", InstrumentID: "i", WindowStart: now.Add(-2 * time.Hour), WindowEnd: now.Add(-time.Hour), Exposures: []model.Exposure{{Filter: "red", DurationMS: 1}}}
	body, _ := json.Marshal(o)
	req := httptest.NewRequest(http.MethodPost, "/v1/observations", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}
