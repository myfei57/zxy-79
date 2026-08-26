package mem

import (
	"errors"

	"biogas/internal/event"
)

var ErrOffsetOutOfRange = errors.New("analyzer offset is out of the calibration range")

type AnalyzerRecord struct {
	Offset   float64 `json:"offset"`
	Revision int     `json:"revision"`
	At       string  `json:"at"`
}

func (s *Service) Calibrate(offset float64) error {
	s.mu.Lock()
	s.offset = offset
	s.mu.Unlock()
	s.bus.Publish(event.Event{Topic: event.TopicAnalyzerCalibrate, Target: "mem", Detail: "analyzer recalibrated"})
	return nil
}

func (s *Service) AnalyzerRevision() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.analyzerRev
}

func (s *Service) AnalyzerOffset() float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.offset
}

func (s *Service) Methane(raw float64) float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return raw + s.offset
}

func (s *Service) UpgradeRate(raw float64) float64 {
	return s.Methane(raw) / methaneThreshold * 100
}
