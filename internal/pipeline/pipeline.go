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
	if _, err = s.data.UpdateObservation(ctx, id, func(v *model.Observation) error { v.State = model.StateCapturing; return nil }); err != nil {
		return model.Observation{}, err
	}
	if err = s.captureAll(ctx, o); err != nil {
		_, _ = s.data.UpdateObservation(context.Background(), id, func(v *model.Observation) error {
			if v.State == model.StateCapturing {
				v.State = model.StateReady
			}
			return nil
		})
		return model.Observation{}, err
	}
	cal := NewCalibrator(s.events)
	if _, err = s.data.UpdateObservation(ctx, id, func(v *model.Observation) error {
		progress := NewProgress(len(v.Exposures))
		for i := range v.Exposures {
			if err := ctx.Err(); err != nil {
				return err
			}
			v.Exposures[i].Checksum = model.ExposureChecksum(o.ID, v.Exposures[i].Filter, v.Exposures[i].DurationMS)
			v.Exposures[i].Calibrated = true
			v.Exposures[i].Quality = "good"
			if err := cal.Check(ctx, v.Exposures[i]); err != nil {
				return err
			}
			progress.MarkContext(ctx)
		}
		if err := ctx.Err(); err != nil {
			return err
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
		if _, ferr := s.data.UpdateObservation(context.Background(), id, func(v *model.Observation) error {
			if v.State == model.StateCapturing {
				v.State = model.StateReady
			}
			return nil
		}); ferr != nil {
			return model.Observation{}, ferr
		}
		return model.Observation{}, err
	}
	return s.data.GetObservation(ctx, id)
}

func (s *Service) captureAll(ctx context.Context, o model.Observation) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	jobs := make(chan int)
	errs := make(chan error, 1)
	done := make(chan struct{})
	progress := NewProgress(len(o.Exposures))
	var workers sync.WaitGroup
	var once sync.Once
	cancelJobs := func() { once.Do(func() { close(jobs) }) }
	for w := 0; w < s.workers; w++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for idx := range jobs {
				select {
				case <-ctx.Done():
					return
				default:
				}
				select {
				case <-ctx.Done():
					return
				case <-time.After(s.delay):
				}
				if ctx.Err() != nil {
					return
				}
				e := o.Exposures[idx]
				e.Checksum = model.ExposureChecksum(o.ID, e.Filter, e.DurationMS)
				s.events.EmitContext(ctx, "exposure.captured", map[string]string{"observation": o.ID, "exposure": e.ID})
				progress.MarkContext(ctx)
			}
		}()
	}
	go func() {
		defer cancelJobs()
		for idx := range o.Exposures {
			select {
			case jobs <- idx:
			case <-ctx.Done():
				select {
				case errs <- ctx.Err():
				default:
				}
				return
			}
		}
		cancelJobs()
		workers.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case err := <-errs:
		cancelJobs()
		workers.Wait()
		select {
		case <-done:
		default:
		}
		return err
	case <-ctx.Done():
		cancelJobs()
		workers.Wait()
		select {
		case <-done:
		default:
		}
		return ctx.Err()
	}
}
