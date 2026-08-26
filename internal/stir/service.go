package stir

import (
	"errors"
	"sync"

	"biogas/internal/event"
	"biogas/internal/store"
)

var (
	ErrMixNotPersisted = errors.New("mixing state is not persisted")
	ErrStirNotRunning  = errors.New("stirrer is not running")
)

type Status struct {
	Running         bool `json:"running"`
	Mixed           bool `json:"mixed"`
	Persisted       bool `json:"persisted"`
	Homogenized     bool `json:"homogenized"`
	MixRevision     int  `json:"mix_revision"`
	RunEpoch        int  `json:"run_epoch"`
	HomogenizeCycle int  `json:"homogenize_cycle"`
}

type RunRecord struct {
	Running bool   `json:"running"`
	Epoch   int    `json:"epoch"`
	At      string `json:"at"`
}

type MixRecord struct {
	Mixed    bool   `json:"mixed"`
	Revision int    `json:"revision"`
	At       string `json:"at"`
}

type HomogenizeRecord struct {
	Homogenized bool   `json:"homogenized"`
	Cycle       int    `json:"cycle"`
	At          string `json:"at"`
}

type Service struct {
	store           *store.Store
	bus             *event.Bus
	mu              sync.Mutex
	running         bool
	mixed           bool
	persisted       bool
	homogenized     bool
	mixRevision     int
	runEpoch        int
	homogenizeCycle int
}

func NewService(st *store.Store, bus *event.Bus) *Service {
	s := &Service{store: st, bus: bus}
	s.restore()
	return s
}

func (s *Service) restore() {
	var run RunRecord
	if ok, err := s.store.Latest("stir/run", &run); err == nil && ok && run.Running {
		s.running = true
		s.runEpoch = run.Epoch
	}
	var mix MixRecord
	if ok, err := s.store.Latest("stir/mix", &mix); err == nil && ok && mix.Mixed {
		s.mixed = true
		s.persisted = true
		s.mixRevision = mix.Revision
	}
	var homo HomogenizeRecord
	if ok, err := s.store.Latest("stir/homogenize", &homo); err == nil && ok && homo.Homogenized {
		s.homogenized = true
		s.homogenizeCycle = homo.Cycle
	}
}

func (s *Service) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	return Status{
		Running:         s.running,
		Mixed:           s.mixed,
		Persisted:       s.persisted,
		Homogenized:     s.homogenized,
		MixRevision:     s.mixRevision,
		RunEpoch:        s.runEpoch,
		HomogenizeCycle: s.homogenizeCycle,
	}
}
