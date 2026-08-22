package model

import (
	"errors"
	"time"
)

var (
	ErrNotFound      = errors.New("observatory entity not found")
	ErrInvalidState  = errors.New("invalid observation state")
	ErrUnavailable   = errors.New("instrument unavailable")
	ErrIncomplete    = errors.New("observation has incomplete exposures")
	ErrCanceled      = errors.New("observation canceled")
	ErrOutsideWindow = errors.New("observation outside window")
)

type ObservationState string

const (
	StatePlanned   ObservationState = "planned"
	StateReady     ObservationState = "ready"
	StateCapturing ObservationState = "capturing"
	StateCaptured  ObservationState = "captured"
	StateArchived  ObservationState = "archived"
	StateCanceled  ObservationState = "canceled"
)

type Target struct {
	ID   string   `json:"id"`
	Name string   `json:"name"`
	RA   float64  `json:"ra"`
	Dec  float64  `json:"dec"`
	Tags []string `json:"tags,omitempty"`
}
type Instrument struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	ApertureMM int      `json:"aperture_mm"`
	Filters    []string `json:"filters"`
	Available  bool     `json:"available"`
}
type Exposure struct {
	ID         string `json:"id"`
	Filter     string `json:"filter"`
	DurationMS int    `json:"duration_ms"`
	Checksum   string `json:"checksum"`
	Calibrated bool   `json:"calibrated"`
	Quality    string `json:"quality"`
}
type Observation struct {
	ID           string           `json:"id"`
	TargetID     string           `json:"target_id"`
	InstrumentID string           `json:"instrument_id"`
	WindowStart  time.Time        `json:"window_start"`
	WindowEnd    time.Time        `json:"window_end"`
	State        ObservationState `json:"state"`
	Exposures    []Exposure       `json:"exposures"`
	Manifest     *ArchiveManifest `json:"manifest,omitempty"`
	CreatedAt    time.Time        `json:"created_at"`
	UpdatedAt    time.Time        `json:"updated_at"`
}
type ArchiveManifest struct {
	ObservationID  string    `json:"observation_id"`
	TargetName     string    `json:"target_name"`
	InstrumentName string    `json:"instrument_name"`
	ExposureCount  int       `json:"exposure_count"`
	Digest         string    `json:"digest"`
	ArchivedAt     time.Time `json:"archived_at"`
}

func (s ObservationState) Terminal() bool { return s == StateArchived || s == StateCanceled }
func (s ObservationState) String() string { return string(s) }
func ValidTransition(from, to ObservationState) bool {
	switch from {
	case StatePlanned:
		return to == StateReady || to == StateCanceled
	case StateReady:
		return to == StateCapturing || to == StateCanceled
	case StateCapturing:
		return to == StateCaptured || to == StateCanceled
	case StateCaptured:
		return to == StateArchived
	case StateArchived, StateCanceled:
		return false
	}
	return false
}
func (o Observation) Clone() Observation {
	c := o
	c.Exposures = append([]Exposure(nil), o.Exposures...)
	if o.Manifest != nil {
		m := *o.Manifest
		c.Manifest = &m
	}
	return c
}
