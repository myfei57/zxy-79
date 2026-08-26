package vent

import (
	"sync"

	"biogas/internal/event"
	"biogas/internal/mem"
	"biogas/internal/store"
)

const (
	DecisionStore = "store"
	DecisionFlare = "flare"
)

type AnalyzerSource interface {
	AnalyzerRevision() int
	AnalyzerOffset() float64
	Quality(raw float64) mem.Quality
}

type Status struct {
	Flaring  bool    `json:"flaring"`
	Baseline float64 `json:"analyzer_baseline"`
}

type LatchRecord struct {
	Flaring     bool   `json:"flaring"`
	AnalyzerRev int    `json:"analyzer_revision"`
	At          string `json:"at"`
}

type Service struct {
	store       *store.Store
	bus         *event.Bus
	mu          sync.Mutex
	flaring     bool
	analyzerRev int
	baseline    float64
}

func NewService(st *store.Store, bus *event.Bus, analyzer AnalyzerSource) *Service {
	s := &Service{store: st, bus: bus}
	s.analyzerRev = analyzer.AnalyzerRevision()
	s.baseline = analyzer.AnalyzerOffset()
	s.restoreLatch()
	return s
}

func (s *Service) restoreLatch() {
	var latch LatchRecord
	if ok, err := s.store.Latest("vent/latch", &latch); err == nil && ok {
		s.flaring = latch.Flaring
	}
}

func (s *Service) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	return Status{Flaring: s.flaring, Baseline: s.baseline}
}
