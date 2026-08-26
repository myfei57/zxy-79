package mem

import (
	"errors"

	"biogas/internal/event"
)

var (
	ErrValveClosed        = errors.New("product valve must be open before pressurizing")
	ErrStaleValveSequence = errors.New("the product valve state changed since the last pressure run")
)

type PressRecord struct {
	Ramping  bool   `json:"ramping"`
	ValveSeq int    `json:"valve_seq"`
	At       string `json:"at"`
}

func (s *Service) Pressurize() error {
	seq, err := s.requireValveOpen()
	if err != nil {
		return err
	}
	rec, ok, err := s.lastPressRecord()
	if err != nil {
		return err
	}
	if ok && rec.ValveSeq != seq {
		return ErrStaleValveSequence
	}
	return s.ramp("mem/press", seq)
}

func (s *Service) Repressurize() error {
	seq, err := s.requireValveOpen()
	if err != nil {
		return err
	}
	rec, ok, err := s.lastPressRecord()
	if err != nil {
		return err
	}
	if ok && rec.ValveSeq != seq {
		return ErrStaleValveSequence
	}
	return s.ramp("mem/press-restart", seq)
}

func (s *Service) requireValveOpen() (int, error) {
	if !s.ValveOpened() {
		return 0, ErrValveClosed
	}
	return s.ValveSequence(), nil
}

func (s *Service) ramp(prefix string, seq int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec := PressRecord{Ramping: true, ValveSeq: seq, At: memStamp()}
	if _, err := s.store.PutSeq(prefix, rec); err != nil {
		return err
	}
	s.bus.Publish(event.Event{Topic: event.TopicPressureRamp, Target: "mem", Detail: "membrane pressure ramping"})
	return nil
}

func (s *Service) lastPressRecord() (PressRecord, bool, error) {
	var rec PressRecord
	found, err := s.store.Latest("mem/press", &rec)
	if err != nil {
		return rec, false, err
	}
	if found {
		return rec, true, nil
	}
	found, err = s.store.Latest("mem/press-restart", &rec)
	return rec, found, err
}
