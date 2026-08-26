package mem

import "biogas/internal/event"

type ValveRecord struct {
	Open bool   `json:"open"`
	Seq  int    `json:"seq"`
	At   string `json:"at"`
}

func (s *Service) OpenValve() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.valveSeq++
	rec := ValveRecord{Open: true, Seq: s.valveSeq, At: memStamp()}
	if _, err := s.store.PutSeq("mem/valve", rec); err != nil {
		return err
	}
	s.valveOpen = true
	s.bus.Publish(event.Event{Topic: event.TopicValveOpen, Target: "mem", Detail: "product valve opened"})
	return nil
}

func (s *Service) CloseValve() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.valveSeq++
	rec := ValveRecord{Open: false, Seq: s.valveSeq, At: memStamp()}
	if _, err := s.store.PutSeq("mem/valve", rec); err != nil {
		return err
	}
	s.valveOpen = false
	return nil
}

func (s *Service) ValveOpened() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.valveOpen {
		return true
	}
	var valve ValveRecord
	ok, err := s.store.Latest("mem/valve", &valve)
	if err != nil {
		return false
	}
	if ok && valve.Open {
		s.valveOpen = true
		s.valveSeq = valve.Seq
		return true
	}
	return false
}

func (s *Service) ValveSequence() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.valveSeq > 0 {
		return s.valveSeq
	}
	var valve ValveRecord
	ok, err := s.store.Latest("mem/valve", &valve)
	if err != nil || !ok {
		return 0
	}
	s.valveSeq = valve.Seq
	return s.valveSeq
}
