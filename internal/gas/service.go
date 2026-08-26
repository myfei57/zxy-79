package gas

import (
	"sync"

	"biogas/internal/event"
	"biogas/internal/store"
)

type Status struct {
	InletOpen bool    `json:"inlet_open"`
	Pressure  float64 `json:"pressure"`
	LatchSeq  int     `json:"latch_seq"`
}

type LatchRecord struct {
	Open bool   `json:"open"`
	Seq  int    `json:"seq"`
	At   string `json:"at"`
}

type PressureRecord struct {
	Pressure float64 `json:"pressure"`
	At       string  `json:"at"`
}

type Service struct {
	store    *store.Store
	bus      *event.Bus
	mu       sync.Mutex
	latched  bool
	latchSeq int
	pressure float64
}

func NewService(st *store.Store, bus *event.Bus) *Service {
	s := &Service{store: st, bus: bus}
	var latch LatchRecord
	if ok, err := st.Latest("gas/latch", &latch); err == nil && ok {
		s.latched = !latch.Open
		s.latchSeq = latch.Seq
	}
	var press PressureRecord
	if ok, err := st.Latest("gas/pressure", &press); err == nil && ok {
		s.pressure = press.Pressure
	}
	return s
}

func (s *Service) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	return Status{InletOpen: !s.latched, Pressure: s.pressure, LatchSeq: s.latchSeq}
}
