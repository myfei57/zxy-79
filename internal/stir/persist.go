package stir

import "biogas/internal/event"

func (s *Service) PersistMix() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.mixRevision++
	rec := MixRecord{Mixed: true, Revision: s.mixRevision, At: stirStamp()}
	if _, err := s.store.PutSeq("stir/mix", rec); err != nil {
		return err
	}
	s.mixed = true
	s.persisted = true
	s.bus.Publish(event.Event{Topic: event.TopicMixPersist, Target: "stir", Detail: "mixing state persisted"})
	return nil
}

func (s *Service) ConfirmMix() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.persisted {
		return nil
	}
	var mix MixRecord
	ok, err := s.store.Latest("stir/mix", &mix)
	if err != nil {
		return err
	}
	if !ok || !mix.Mixed {
		return ErrMixNotPersisted
	}
	s.mixed = true
	s.persisted = true
	s.mixRevision = mix.Revision
	return nil
}

func (s *Service) MixRevision() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.persisted {
		return s.mixRevision
	}
	var mix MixRecord
	ok, err := s.store.Latest("stir/mix", &mix)
	if err != nil || !ok || !mix.Mixed {
		return 0
	}
	s.mixed = true
	s.persisted = true
	s.mixRevision = mix.Revision
	return s.mixRevision
}
