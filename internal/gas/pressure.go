package gas

import (
	"errors"

	"biogas/internal/event"
)

var ErrInletLatched = errors.New("inlet is latched")

func (s *Service) StoreGas(volume float64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.latched {
		return ErrInletLatched
	}
	s.pressure += volume
	if _, err := s.store.PutSeq("gas/pressure", PressureRecord{Pressure: s.pressure, At: gasStamp()}); err != nil {
		s.pressure -= volume
		return err
	}
	s.bus.Publish(event.Event{Topic: event.TopicGasStore, Target: "gas", Detail: "gas stored"})
	return nil
}
