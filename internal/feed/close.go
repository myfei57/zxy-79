package feed

import "biogas/internal/event"

func (s *Service) CloseValve() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec := ValveRecord{Open: false, At: feedStamp()}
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
	return s.closeSeq
}
