package stir

import "biogas/internal/event"

func (s *Service) Homogenize() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.homogenizeCycle++
	rec := HomogenizeRecord{Homogenized: true, Cycle: s.homogenizeCycle, At: stirStamp()}
	if _, err := s.store.PutSeq("stir/homogenize", rec); err != nil {
		return err
	}
	s.homogenized = true
	s.bus.Publish(event.Event{Topic: event.TopicHomogenize, Target: "stir", Detail: "tank homogenized"})
	return nil
}

func (s *Service) Homogenized() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.homogenized {
		return true
	}
	var homo HomogenizeRecord
	ok, err := s.store.Latest("stir/homogenize", &homo)
	if err != nil {
		return false
	}
	if ok && homo.Homogenized {
		s.homogenized = true
		s.homogenizeCycle = homo.Cycle
		return true
	}
	return false
}

func (s *Service) HomogenizeCycle() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.homogenized {
		return s.homogenizeCycle
	}
	var homo HomogenizeRecord
	ok, err := s.store.Latest("stir/homogenize", &homo)
	if err != nil || !ok || !homo.Homogenized {
		return 0
	}
	s.homogenized = true
	s.homogenizeCycle = homo.Cycle
	return s.homogenizeCycle
}
