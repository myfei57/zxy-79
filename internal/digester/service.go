package digester

import (
	"errors"
	"sync"

	"biogas/internal/event"
	"biogas/internal/store"
)

var (
	ErrUnknownSensor = errors.New("unknown sensor")
	ErrUnknownZone   = errors.New("unknown zone")
)

type InletGate interface {
	EngageInletLatch() error
	ReleaseInlet() error
	InletOpen() bool
	LatchSequence() int
}

type Status struct {
	Alarm         bool               `json:"alarm"`
	LatchReleased bool               `json:"latch_released"`
	MapRevision   int                `json:"map_revision"`
	Sensors       map[string]float64 `json:"sensors"`
	Mapping       map[string]string  `json:"mapping"`
	ZoneTemps     map[string]float64 `json:"zone_temps"`
}

type Service struct {
	store       *store.Store
	bus         *event.Bus
	inlet       InletGate
	mu          sync.Mutex
	alarm       bool
	sensors     map[string]float64
	mapping     map[string]string
	mapRevision int
}

func NewService(st *store.Store, bus *event.Bus) *Service {
	s := &Service{store: st, bus: bus}
	s.seedSensors()
	var persisted map[string]string
	if ok, err := st.Get("digester/map", &persisted); err == nil && ok && len(persisted) > 0 {
		s.mapping = persisted
		s.mapRevision = 1
	} else {
		s.seedMapping()
		_ = s.store.Put("digester/map", s.mappingCopy())
	}
	return s
}

func (s *Service) SetInlet(gate InletGate) {
	s.inlet = gate
}

func (s *Service) Status() Status {
	s.mu.Lock()
	sensors := make(map[string]float64, len(s.sensors))
	for k, v := range s.sensors {
		sensors[k] = v
	}
	mapping := s.mappingCopy()
	revision := s.mapRevision
	alarm := s.alarm
	s.mu.Unlock()
	zoneTemps := make(map[string]float64)
	for zone := range mapping {
		if temp, ok := s.ZoneTemp(zone); ok {
			zoneTemps[zone] = temp
		}
	}
	released := true
	if s.inlet != nil {
		released = s.inlet.InletOpen()
	}
	return Status{
		Alarm:         alarm,
		LatchReleased: released,
		MapRevision:   revision,
		Sensors:       sensors,
		Mapping:       mapping,
		ZoneTemps:     zoneTemps,
	}
}
