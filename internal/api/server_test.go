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

func TestHealth(t *testing.T) {
	d := store.New()
	c := catalog.New(d)
	_ = c.Seed(context.Background())
	h := New(c, schedule.New(d, c), pipeline.New(d, telemetry.New(), 1, time.Millisecond), archive.New(d, c, telemetry.New()), &telemetry.Metrics{}).Handler()
	r := httptest.NewRecorder()
	h.ServeHTTP(r, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if r.Code != 200 {
		t.Fatal(r.Code)
	}
}
func TestCreateTarget(t *testing.T) {
	d := store.New()
	c := catalog.New(d)
	h := New(c, schedule.New(d, c), pipeline.New(d, telemetry.New(), 1, time.Millisecond), archive.New(d, c, telemetry.New()), &telemetry.Metrics{}).Handler()
	body, _ := json.Marshal(model.Target{ID: "t", Name: "Target", RA: 1, Dec: 2})
	r := httptest.NewRecorder()
	h.ServeHTTP(r, httptest.NewRequest(http.MethodPost, "/v1/targets", bytes.NewReader(body)))
	if r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}
}
