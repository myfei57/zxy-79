package audit

import (
	"biogas/internal/event"
	"biogas/internal/store"
)

type Service struct {
	store *store.Store
}

func NewService(st *store.Store) *Service {
	return &Service{store: st}
}

func (s *Service) Handle(ev event.Event) {
	_, _ = s.store.PutSeq("audit", NewEntry(ev))
}

func (s *Service) Log(topic, target, detail string) error {
	_, err := s.store.PutSeq("audit", NewEntry(event.Event{Topic: topic, Target: target, Detail: detail}))
	return err
}
