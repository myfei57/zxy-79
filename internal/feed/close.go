package feed

import "biogas/internal/event"

func (s *Service) CloseValve() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closeSeq++
	rec := ValveRecord{Open: false, Seq: s.closeSeq, At: feedStamp()}
	if _, err := s.store.PutSeq("feed/valve", rec); err != nil {
		return err
	}
	s.valveOpen = false
	s.bus.Publish(event.Event{Topic: event.TopicFeedValveClose, Target: "feed", Detail: "feed valve closed"})
	return nil
}

func (s *Service) ValveClosed() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return !s.valveOpen
}

func (s *Service) CloseSequence() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closeSeq > 0 {
		return s.closeSeq
	}
	var valve ValveRecord
	ok, err := s.store.Latest("feed/valve", &valve)
	if err != nil || !ok {
		return 0
	}
	s.closeSeq = valve.Seq
	return s.closeSeq
}
