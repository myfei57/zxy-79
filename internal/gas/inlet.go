package gas

import "biogas/internal/event"

func (s *Service) EngageInletLatch() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec := LatchRecord{Open: false, At: gasStamp()}
	if _, err := s.store.PutSeq("gas/latch", rec); err != nil {
		return err
	}
	s.latched = true
	s.bus.Publish(event.Event{Topic: event.TopicInletLatch, Target: "gas", Detail: "inlet latched"})
	return nil
}

func (s *Service) ReleaseInlet() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.latched {
		return nil
	}
	rec := LatchRecord{Open: true, At: gasStamp()}
	if _, err := s.store.PutSeq("gas/latch", rec); err != nil {
		return err
	}
	s.bus.Publish(event.Event{Topic: event.TopicInletRelease, Target: "gas", Detail: "inlet released"})
	return nil
}

func (s *Service) LatchSequence() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.latchSeq
}

func (s *Service) InletOpen() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return !s.latched
}
