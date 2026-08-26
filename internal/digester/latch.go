package digester

import (
	"errors"

	"biogas/internal/event"
)

var (
	ErrLatchNotEngaged   = errors.New("inlet latch is not engaged")
	ErrLatchStillEngaged = errors.New("inlet latch is still engaged after release")
)

type ClearRecord struct {
	LatchSeq int    `json:"latch_seq"`
	At       string `json:"at"`
}

func (s *Service) ClearPressureAlarm() error {
	seq, err := s.requireEngaged()
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.alarm = false
	s.mu.Unlock()
	if _, err := s.store.PutSeq("digester/clear", ClearRecord{LatchSeq: seq, At: digesterStamp()}); err != nil {
		return err
	}
	if err := s.inlet.ReleaseInlet(); err != nil {
		return err
	}
	if !s.inlet.InletOpen() {
		return ErrLatchStillEngaged
	}
	s.bus.Publish(event.Event{Topic: event.TopicAlarmClear, Target: "digester", Detail: "pressure alarm cleared"})
	return nil
}

func (s *Service) requireEngaged() (int, error) {
	s.mu.Lock()
	alarm := s.alarm
	s.mu.Unlock()
	if !alarm {
		return 0, ErrLatchNotEngaged
	}
	if s.inlet == nil {
		return 0, ErrLatchNotEngaged
	}
	seq := s.inlet.LatchSequence()
	if seq == 0 {
		return 0, ErrLatchNotEngaged
	}
	return seq, nil
}
