package vent

import (
	"errors"

	"biogas/internal/event"
	"biogas/internal/mem"
)

var ErrAnalyzerChanged = errors.New("the analyzer was recalibrated; recheck the gas quality")

func (s *Service) Reconcile(mem AnalyzerSource, raw float64) error {
	decision := s.Decide(mem, raw)
	quality := mem.Quality(raw)
	if decision == DecisionStore {
		return s.releaseLatch(quality)
	}
	return s.engageLatch(quality)
}

func (s *Service) releaseLatch(quality mem.Quality) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.flaring {
		return nil
	}
	if quality.AnalyzerRev != s.analyzerRev {
		return ErrAnalyzerChanged
	}
	rec := LatchRecord{Flaring: false, AnalyzerRev: quality.AnalyzerRev, At: ventStamp()}
	if _, err := s.store.PutSeq("vent/latch", rec); err != nil {
		return err
	}
	s.flaring = false
	s.bus.Publish(event.Event{Topic: event.TopicFlareChange, Target: "vent", Detail: "flare released"})
	return nil
}

func (s *Service) engageLatch(quality mem.Quality) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.flaring {
		return nil
	}
	rec := LatchRecord{Flaring: true, AnalyzerRev: quality.AnalyzerRev, At: ventStamp()}
	if _, err := s.store.PutSeq("vent/latch", rec); err != nil {
		return err
	}
	s.flaring = true
	s.bus.Publish(event.Event{Topic: event.TopicFlareChange, Target: "vent", Detail: "flare engaged"})
	return nil
}

func (s *Service) Flaring() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.flaring
}
