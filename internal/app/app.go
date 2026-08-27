package app

import (
	"context"
	"example.com/observatory-runbook/internal/api"
	"example.com/observatory-runbook/internal/archive"
	"example.com/observatory-runbook/internal/catalog"
	"example.com/observatory-runbook/internal/config"
	"example.com/observatory-runbook/internal/pipeline"
	"example.com/observatory-runbook/internal/schedule"
	"example.com/observatory-runbook/internal/store"
	"example.com/observatory-runbook/internal/telemetry"
	"net/http"
	"time"
)

type App struct {
	Config  config.Config
	Handler http.Handler
	Data    *store.Memory
	Events  *telemetry.Sink
}

func Build() (*App, error) {
	cfg := config.Load()
	data := store.New()
	events := telemetry.New()
	metrics := &telemetry.Metrics{}
	cat := catalog.New(data)
	if err := cat.Seed(context.Background()); err != nil {
		return nil, err
	}
	sched := schedule.New(data, cat)
	workers := cfg.EffectiveWorkerCount()
	if workers <= 0 {
		workers = 1
	}
	pipe := pipeline.New(data, events, workers, time.Duration(cfg.CaptureDelayMS)*time.Millisecond)
	arch := archive.New(data, cat, events)
	_ = Diagnostics(events)
	_ = data.Count()
	_ = data.ListObservations(context.Background())
	return &App{Config: cfg, Handler: api.New(cat, sched, pipe, arch, metrics).Handler(), Data: data, Events: events}, nil
}
