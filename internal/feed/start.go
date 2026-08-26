package feed

import "biogas/internal/event"

func (s *Service) Start() error {
	if err := s.stir.ConfirmMix(); err != nil {
		return err
	}
	return s.openFeed("feed/run", s.stir.MixRevision())
}

func (s *Service) StartAfterRestart() error {
	if err := s.stir.ConfirmMix(); err != nil {
		return err
	}
	rev := s.stir.MixRevision()
	checkpoint, ok, err := s.checkpoint()
	if err != nil {
		return err
	}
	if !ok {
		return ErrNoCheckpoint
	}
	if rev != checkpoint.MixRev {
		return ErrStaleCheckpoint
	}
	return s.openFeed("feed/run-restart", rev)
}

func (s *Service) openFeed(prefix string, rev int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec := FeedRunRecord{RunID: newID(), MixRev: rev, At: feedStamp()}
	if _, err := s.store.PutSeq(prefix, rec); err != nil {
		return err
	}
	s.valveOpen = true
	s.lastRun = rec.At
	s.checkpointRev = rev
	s.bus.Publish(event.Event{Topic: event.TopicFeedStart, Target: "feed", Detail: "feed started"})
	return nil
}

func (s *Service) checkpoint() (FeedRunRecord, bool, error) {
	var rec FeedRunRecord
	found, err := s.store.Latest("feed/run", &rec)
	if err != nil {
		return rec, false, err
	}
	if found {
		return rec, true, nil
	}
	found, err = s.store.Latest("feed/run-restart", &rec)
	return rec, found, err
}
