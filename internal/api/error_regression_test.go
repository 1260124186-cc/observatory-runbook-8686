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
	"strings"
	"testing"
	"time"
)

func TestUnavailableInstrumentErrorPreservesCause(t *testing.T) {
	data := store.New()
	catalogue := catalog.New(data)
	if err := catalogue.RegisterTarget(context.Background(), model.Target{ID: "t-error", Name: "Target", RA: 1, Dec: 2}); err != nil {
		t.Fatal(err)
	}
	if err := catalogue.RegisterInstrument(context.Background(), model.Instrument{ID: "closed-cam", Name: "Closed Camera", ApertureMM: 200, Filters: []string{"red"}, Available: false}); err != nil {
		t.Fatal(err)
	}
	h := New(catalogue, schedule.New(data, catalogue), pipeline.New(data, telemetry.New(), 1, time.Millisecond), archive.New(data, catalogue, telemetry.New()), &telemetry.Metrics{}).Handler()
	body, _ := json.Marshal(model.Observation{ID: "error-observation", TargetID: "t-error", InstrumentID: "closed-cam", WindowStart: time.Now().Add(-time.Hour), WindowEnd: time.Now().Add(time.Hour), Exposures: []model.Exposure{{Filter: "red", DurationMS: 1}}})
	r := httptest.NewRecorder()
	h.ServeHTTP(r, httptest.NewRequest(http.MethodPost, "/v1/observations", bytes.NewReader(body)))
	if r.Code != http.StatusBadRequest || !strings.Contains(r.Body.String(), "instrument unavailable") {
		t.Fatalf("status=%d body=%s", r.Code, r.Body.String())
	}
}
