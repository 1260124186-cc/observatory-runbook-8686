package api

import (
	"context"
	"encoding/json"
	"errors"
	"example.com/observatory-runbook/internal/archive"
	"example.com/observatory-runbook/internal/catalog"
	"example.com/observatory-runbook/internal/model"
	"example.com/observatory-runbook/internal/pipeline"
	"example.com/observatory-runbook/internal/schedule"
	"example.com/observatory-runbook/internal/telemetry"
	"net/http"
	"strings"
	"time"
)

type Server struct {
	catalog  *catalog.Service
	schedule *schedule.Service
	pipeline *pipeline.Service
	archive  *archive.Service
	metrics  *telemetry.Metrics
}

func New(c *catalog.Service, s *schedule.Service, p *pipeline.Service, a *archive.Service, m *telemetry.Metrics) *Server {
	return &Server{catalog: c, schedule: s, pipeline: p, archive: a, metrics: m}
}
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.health)
	mux.HandleFunc("/v1/targets", s.targets)
	mux.HandleFunc("/v1/instruments", s.instruments)
	mux.HandleFunc("/v1/observations", s.observations)
	mux.HandleFunc("/v1/observations/", s.observation)
	return withJSON(withMetrics(s.metrics, mux))
}
func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	_, _ = s.metrics.Values()
	writeJSON(w, 200, map[string]string{"status": "healthy"})
}
func (s *Server) targets(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		allowMethods(w, http.MethodPost)
		writeError(w, 405, "method not allowed")
		return
	}
	var t model.Target
	if !decode(r, &t) {
		writeError(w, 400, "invalid target")
		return
	}
	if err := s.catalog.RegisterTarget(r.Context(), t); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	writeJSON(w, 201, t)
}
func (s *Server) instruments(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		allowMethods(w, http.MethodPost)
		writeError(w, 405, "method not allowed")
		return
	}
	var i model.Instrument
	if !decode(r, &i) {
		writeError(w, 400, "invalid instrument")
		return
	}
	if err := s.catalog.RegisterInstrument(r.Context(), i); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	writeJSON(w, 201, i)
}
func (s *Server) observations(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		allowMethods(w, http.MethodPost)
		writeError(w, 405, "method not allowed")
		return
	}
	var o model.Observation
	if !decode(r, &o) {
		writeError(w, 400, "invalid observation")
		return
	}
	created, err := s.schedule.Create(r.Context(), o)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, model.ErrOutsideWindow) {
			status = http.StatusUnprocessableEntity
		}
		writeError(w, status, err.Error())
		return
	}
	writeJSON(w, 201, created)
}
func (s *Server) observation(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 3 {
		writeError(w, 404, "not found")
		return
	}
	id := pathID(parts[2])
	var out model.Observation
	var err error
	if len(parts) == 3 && r.Method == http.MethodGet {
		out, err = s.schedule.Get(r.Context(), id)
	} else if len(parts) < 4 {
		writeError(w, 404, "not found")
		return
	} else {
		action := parts[3]
		switch action {
		case "prepare":
			out, err = s.prepare(r.Context(), id)
		case "execute":
			out, err = s.pipeline.Execute(r.Context(), id)
		case "archive":
			out, err = s.archive.Archive(r.Context(), id)
		default:
			writeError(w, 404, "not found")
			return
		}
	}
	if err != nil {
		status := 400
		if errors.Is(err, model.ErrOutsideWindow) {
			status = 422
		}
		if errors.Is(err, model.ErrNotFound) {
			status = 404
		}
		writeError(w, status, err.Error())
		return
	}
	writeJSON(w, 200, out)
}
func (s *Server) prepare(ctx context.Context, id string) (model.Observation, error) {
	o, err := s.schedule.Get(ctx, id)
	if err != nil {
		return model.Observation{}, err
	}
	if _, err = s.catalog.ResolveInstrument(ctx, o.InstrumentID); err != nil {
		return model.Observation{}, err
	}
	return s.schedule.Transition(ctx, id, model.StateReady)
}
func decode(r *http.Request, v any) bool {
	_ = readBody
	_ = isJSON
	_ = model.DecodeObservation

	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v) == nil
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	contentType(w)
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
func withJSON(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}
func withMetrics(m *telemetry.Metrics, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m.Request()
		if r.Method == http.MethodOptions {
			m.Failure()
		}
		next.ServeHTTP(w, r)
	})
}

var _ = time.Second
