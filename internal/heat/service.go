package heat

import (
	"sync"

	"biogas/internal/event"
	"biogas/internal/store"
)

type StirRunner interface {
	RequireRunning() error
	RunEpoch() int
}

type ZoneSource interface {
	MapRevision() int
	SensorMap() map[string]string
	SensorTemp(sensor string) (float64, bool)
}

type Status struct {
	Ramping   bool `json:"ramping"`
	MapCache  int  `json:"map_cache_revision"`
	StirEpoch int  `json:"stir_epoch"`
}

type RampRecord struct {
	Ramping bool   `json:"ramping"`
	Epoch   int    `json:"epoch"`
	At      string `json:"at"`
}

type Service struct {
	store     *store.Store
	bus       *event.Bus
	stir      StirRunner
	zones     ZoneSource
	mu        sync.Mutex
	ramping   bool
	cachedRev int
	cachedMap map[string]string
	lastEpoch int
}

func NewService(st *store.Store, bus *event.Bus, stir StirRunner, zones ZoneSource) *Service {
	s := &Service{store: st, bus: bus, stir: stir, zones: zones}
	s.refreshMap()
	s.restoreRamp()
	return s
}

func (s *Service) restoreRamp() {
	var ramp RampRecord
	if ok, err := s.store.Latest("heat/ramp", &ramp); err == nil && ok && ramp.Ramping {
		s.ramping = true
		s.lastEpoch = ramp.Epoch
	}
}

func (s *Service) refreshMap() {
	s.cachedRev = s.zones.MapRevision()
	s.cachedMap = s.zones.SensorMap()
}

func (s *Service) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	return Status{Ramping: s.ramping, MapCache: s.cachedRev, StirEpoch: s.lastEpoch}
}
