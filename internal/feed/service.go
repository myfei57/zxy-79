package feed

import (
	"errors"
	"sync"

	"biogas/internal/event"
	"biogas/internal/store"
)

var (
	ErrNotHomogenized  = errors.New("tank is not homogenized")
	ErrStaleCheckpoint = errors.New("feed checkpoint is stale; the mixing state changed")
	ErrNoCheckpoint    = errors.New("no feed checkpoint exists")
)

type StirGate interface {
	ConfirmMix() error
	MixRevision() int
	Homogenized() bool
	HomogenizeCycle() int
}

type Status struct {
	ValveOpen     bool   `json:"valve_open"`
	LastRun       string `json:"last_run"`
	CheckpointRev int    `json:"checkpoint_revision"`
}

type FeedRunRecord struct {
	RunID  string `json:"run_id"`
	MixRev int    `json:"mix_revision"`
	At     string `json:"at"`
}

type ValveRecord struct {
	Open bool   `json:"open"`
	Seq  int    `json:"seq"`
	At   string `json:"at"`
}

type AlkaliRecord struct {
	Dosed bool   `json:"dosed"`
	Cycle int    `json:"cycle"`
	At    string `json:"at"`
}

type Service struct {
	store         *store.Store
	bus           *event.Bus
	stir          StirGate
	mu            sync.Mutex
	valveOpen     bool
	lastRun       string
	checkpointRev int
	closeSeq      int
}

func NewService(st *store.Store, bus *event.Bus, stir StirGate) *Service {
	s := &Service{store: st, bus: bus, stir: stir}
	s.restore()
	return s
}

func (s *Service) restore() {
	var valve ValveRecord
	if ok, err := s.store.Latest("feed/valve", &valve); err == nil && ok {
		s.valveOpen = valve.Open
		s.closeSeq = valve.Seq
	}
	rec, ok, err := s.checkpoint()
	if err == nil && ok {
		s.lastRun = rec.At
		s.checkpointRev = rec.MixRev
	}
}

func (s *Service) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	return Status{ValveOpen: s.valveOpen, LastRun: s.lastRun, CheckpointRev: s.checkpointRev}
}
