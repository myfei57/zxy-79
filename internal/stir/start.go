package stir

import "biogas/internal/event"

func (s *Service) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.runEpoch++
	rec := RunRecord{Running: true, Epoch: s.runEpoch, At: stirStamp()}
	if _, err := s.store.PutSeq("stir/run", rec); err != nil {
		return err
	}
	s.running = true
	s.bus.Publish(event.Event{Topic: event.TopicStirStart, Target: "stir", Detail: "stirrer started"})
	return nil
}

func (s *Service) RequireRunning() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running {
		return nil
	}
	var run RunRecord
	ok, err := s.store.Latest("stir/run", &run)
	if err != nil {
		return err
	}
	if !ok || !run.Running {
		return ErrStirNotRunning
	}
	s.running = true
	s.runEpoch = run.Epoch
	return nil
}

func (s *Service) RunEpoch() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running {
		return s.runEpoch
	}
	var run RunRecord
	ok, err := s.store.Latest("stir/run", &run)
	if err != nil || !ok || !run.Running {
		return 0
	}
	s.running = true
	s.runEpoch = run.Epoch
	return s.runEpoch
}
