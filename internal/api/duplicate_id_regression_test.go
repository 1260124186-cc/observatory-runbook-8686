package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"example.com/observatory-runbook/internal/archive"
	"example.com/observatory-runbook/internal/catalog"
	"example.com/observatory-runbook/internal/model"
	"example.com/observatory-runbook/internal/pipeline"
	"example.com/observatory-runbook/internal/schedule"
	"example.com/observatory-runbook/internal/store"
	"example.com/observatory-runbook/internal/telemetry"
)

func TestDuplicateObservationRequestReturnsConflict(t *testing.T) {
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
	o := model.Observation{ID: "same", TargetID: "t", InstrumentID: "i", WindowStart: now.Add(-time.Minute), WindowEnd: now.Add(time.Hour), Exposures: []model.Exposure{{Filter: "red", DurationMS: 1}}}
	body, _ := json.Marshal(o)
	for n, want := range []int{http.StatusCreated, http.StatusConflict} {
		req := httptest.NewRequest(http.MethodPost, "/v1/observations", bytes.NewReader(body))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("request %d status=%d body=%s want=%d", n, rec.Code, rec.Body.String(), want)
		}
	}
}
