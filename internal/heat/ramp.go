package heat

import (
	"errors"

	"biogas/internal/event"
)

var (
	ErrStaleStirEpoch = errors.New("the stirrer restarted since the previous heating run")
	ErrNoInitialRamp  = errors.New("heater has no initial ramp on record")
)

func (s *Service) Ramp() error {
	if err := s.stir.RequireRunning(); err != nil {
		return err
	}
	return s.ramp("heat/ramp", s.stir.RunEpoch())
}

func (s *Service) Reheat() error {
	epoch, err := s.requireCurrentRun()
	if err != nil {
		return err
	}
	return s.ramp("heat/reheat", epoch)
}

func (s *Service) requireCurrentRun() (int, error) {
	if err := s.stir.RequireRunning(); err != nil {
		return 0, err
	}
	epoch := s.stir.RunEpoch()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.lastEpoch == 0 {
		return 0, ErrNoInitialRamp
	}
	if epoch != s.lastEpoch {
		return 0, ErrStaleStirEpoch
	}
	return epoch, nil
}

func (s *Service) ramp(prefix string, epoch int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec := RampRecord{Ramping: true, Epoch: epoch, At: heatStamp()}
	if _, err := s.store.PutSeq(prefix, rec); err != nil {
		return err
	}
	s.ramping = true
	s.lastEpoch = epoch
	s.bus.Publish(event.Event{Topic: event.TopicHeatRamp, Target: "heat", Detail: "heater ramping"})
	return nil
}
