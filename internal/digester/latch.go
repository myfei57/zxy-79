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
	s.mu.Lock()
	s.alarm = false
	s.mu.Unlock()
	s.bus.Publish(event.Event{Topic: event.TopicAlarmClear, Target: "digester", Detail: "pressure alarm cleared"})
	return nil
}

