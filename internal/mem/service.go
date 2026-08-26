package mem

import (
	"sync"

	"biogas/internal/event"
	"biogas/internal/store"
)

const methaneThreshold = 0.55

type Status struct {
	ValveOpen        bool    `json:"valve_open"`
	Offset           float64 `json:"analyzer_offset"`
	AnalyzerRevision int     `json:"analyzer_revision"`
}

type Quality struct {
	Raw         float64 `json:"raw"`
	Methane     float64 `json:"methane"`
	Rate        float64 `json:"rate"`
	OK          bool    `json:"ok"`
	AnalyzerRev int     `json:"analyzer_revision"`
}

type Service struct {
	store       *store.Store
	bus         *event.Bus
	mu          sync.Mutex
	valveOpen   bool
	valveSeq    int
	offset      float64
	analyzerRev int
}

func NewService(st *store.Store, bus *event.Bus) *Service {
	s := &Service{store: st, bus: bus}
	s.restore()
	return s
}

func (s *Service) restore() {
	var valve ValveRecord
	if ok, err := s.store.Latest("mem/valve", &valve); err == nil && ok {
		s.valveOpen = valve.Open
		s.valveSeq = valve.Seq
	}
	var analyzer AnalyzerRecord
	if ok, err := s.store.Latest("mem/analyzer", &analyzer); err == nil && ok {
		s.offset = analyzer.Offset
		s.analyzerRev = analyzer.Revision
	}
}

func (s *Service) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	return Status{
		ValveOpen:        s.valveOpen,
		Offset:           s.offset,
		AnalyzerRevision: s.analyzerRev,
	}
}
