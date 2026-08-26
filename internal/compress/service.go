package compress

import (
	"errors"
	"sync"

	"biogas/internal/desul"
	"biogas/internal/event"
	"biogas/internal/store"
)

var (
	ErrFeedValveOpen = errors.New("feed valve must be closed before stopping")
	ErrEmptyCert     = errors.New("run record carries no outlet certificate")
	ErrStaleCert     = errors.New("the outlet certificate changed since the last run")
)

type DesulGate interface {
	RequireVerified() (desul.VerifiedRecord, error)
	CertCurrent(certID string) bool
}

type RampTarget interface {
	Pressurize() error
	Repressurize() error
}

type FeedValve interface {
	ValveClosed() bool
	CloseSequence() int
}

type Status struct {
	Running   bool `json:"running"`
	StopValid bool `json:"stop_valid"`
}

type RunRecord struct {
	Running bool   `json:"running"`
	CertID  string `json:"cert_id"`
	At      string `json:"at"`
}

type StopRecord struct {
	Stopped  bool   `json:"stopped"`
	ValveSeq int    `json:"valve_seq"`
	At       string `json:"at"`
}

type Service struct {
	store   *store.Store
	bus     *event.Bus
	desul   DesulGate
	mem     RampTarget
	feed    FeedValve
	mu      sync.Mutex
	running bool
}

func NewService(st *store.Store, bus *event.Bus, desul DesulGate, mem RampTarget) *Service {
	s := &Service{store: st, bus: bus, desul: desul, mem: mem}
	var run RunRecord
	if ok, err := st.Latest("compress/run", &run); err == nil && ok && run.Running {
		s.running = true
	}
	return s
}

func (s *Service) SetFeedValve(feed FeedValve) {
	s.feed = feed
}

func (s *Service) Status() Status {
	s.mu.Lock()
	running := s.running
	s.mu.Unlock()
	valid, _ := s.StopRecordValid()
	return Status{Running: running, StopValid: valid}
}
