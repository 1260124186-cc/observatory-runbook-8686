package pipeline

import (
	"context"
	"example.com/observatory-runbook/internal/model"
	"example.com/observatory-runbook/internal/store"
	"example.com/observatory-runbook/internal/telemetry"
	"fmt"
	"sync"
	"time"
)

type Service struct {
	data    *store.Memory
	events  *telemetry.Sink
	workers int
	delay   time.Duration
}

func New(data *store.Memory, events *telemetry.Sink, workers int, delay time.Duration) *Service {
	return &Service{data: data, events: events, workers: workers, delay: delay}
}
func (s *Service) Execute(ctx context.Context, id string) (model.Observation, error) {
	o, err := s.data.GetObservation(ctx, id)
	if err != nil {
		return model.Observation{}, err
	}
	if o.State != model.StateReady {
		return model.Observation{}, fmt.Errorf("execute requires ready state")
	}
	if s.workers <= 0 {
		return model.Observation{}, fmt.Errorf("worker count must be positive")
	}
	if _, err = s.data.UpdateObservation(ctx, id, func(v *model.Observation) error { v.State = model.StateCapturing; return nil }); err != nil {
		return model.Observation{}, err
	}
	if err = s.captureAll(ctx, o); err != nil {
		_, _ = s.data.UpdateObservation(context.Background(), id, func(v *model.Observation) error { v.State = model.StateReady; return nil })
		return model.Observation{}, err
	}
	cal := NewCalibrator(s.events)
	if _, err = s.data.UpdateObservation(ctx, id, func(v *model.Observation) error {
		progress := NewProgress(len(v.Exposures))
		for i := range v.Exposures {
			v.Exposures[i].Checksum = model.ExposureChecksum(o.ID, v.Exposures[i].Filter, v.Exposures[i].DurationMS)
			v.Exposures[i].Calibrated = true
			v.Exposures[i].Quality = "good"
			if err := cal.Check(ctx, v.Exposures[i]); err != nil {
				return err
			}
			progress.Mark()
		}
		if !progress.Done() {
			return fmt.Errorf("capture progress incomplete: %s", progress.String())
		}
		if err := QualityGate(ctx, v.Exposures); err != nil {
			return err
		}
		v.State = model.StateCaptured
		return nil
	}); err != nil {
		return model.Observation{}, err
	}
	return s.data.GetObservation(ctx, id)
}

func (s *Service) captureAll(ctx context.Context, o model.Observation) error {
	workerCount := s.workers
	if workerCount <= 0 {
		workerCount = 1
	}
	if workerCount > len(o.Exposures) {
		workerCount = len(o.Exposures)
	}
	jobs := make(chan int)
	errs := make(chan error, 1)
	done := make(chan struct{})
	progress := NewProgress(len(o.Exposures))
	progress.SetWorkers(workerCount)
	var workers sync.WaitGroup
	for w := 0; w < workerCount; w++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for idx := range jobs {
				select {
				case <-ctx.Done():
					return
				default:
				}
				time.Sleep(s.delay)
				e := o.Exposures[idx]
				e.Checksum = model.ExposureChecksum(o.ID, e.Filter, e.DurationMS)
				s.events.Emit("exposure.captured", map[string]string{"observation": o.ID, "exposure": e.ID})
				progress.Mark()
			}
		}()
	}
	go func() {
		for idx := range o.Exposures {
			select {
			case jobs <- idx:
			case <-ctx.Done():
				errs <- ctx.Err()
				return
			}
		}
		close(jobs)
		workers.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case err := <-errs:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}
