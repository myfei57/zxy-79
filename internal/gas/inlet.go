package gas

import "biogas/internal/event"

func (s *Service) EngageInletLatch() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.latchSeq++
	rec := LatchRecord{Open: false, Seq: s.latchSeq, At: gasStamp()}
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
	s.latchSeq++
	rec := LatchRecord{Open: true, Seq: s.latchSeq, At: gasStamp()}
	if _, err := s.store.PutSeq("gas/latch", rec); err != nil {
		return err
	}
	s.latched = false
	s.bus.Publish(event.Event{Topic: event.TopicInletRelease, Target: "gas", Detail: "inlet released"})
	return nil
}

func (s *Service) LatchSequence() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.latchSeq > 0 {
		return s.latchSeq
	}
	var latch LatchRecord
	ok, err := s.store.Latest("gas/latch", &latch)
	if err != nil || !ok {
		return 0
	}
	s.latched = !latch.Open
	s.latchSeq = latch.Seq
	return s.latchSeq
}

func (s *Service) InletOpen() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return !s.latched
}
