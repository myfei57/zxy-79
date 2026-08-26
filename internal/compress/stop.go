package compress

import "biogas/internal/event"

type ShutdownManifest struct {
	LastValveSeq int    `json:"last_valve_seq"`
	At           string `json:"at"`
}

type ShutdownCheck struct {
	ValveSeq  int    `json:"valve_seq"`
	Confirmed bool   `json:"confirmed"`
	At        string `json:"at"`
}

func (s *Service) Stop() error {
	if s.feed == nil {
		return ErrFeedValveOpen
	}
	if !s.feed.ValveClosed() {
		return ErrFeedValveOpen
	}
	seq := s.feed.CloseSequence()
	s.mu.Lock()
	defer s.mu.Unlock()
	rec := StopRecord{Stopped: true, ValveSeq: seq, At: compressStamp()}
	if _, err := s.store.PutSeq("compress/stop", rec); err != nil {
		return err
	}
	manifest := ShutdownManifest{LastValveSeq: seq, At: rec.At}
	if _, err := s.store.PutSeq("compress/shutdown", manifest); err != nil {
		return err
	}
	check := ShutdownCheck{ValveSeq: seq, Confirmed: s.feed.ValveClosed(), At: compressStamp()}
	if !check.Confirmed {
		return ErrFeedValveOpen
	}
	if _, err := s.store.PutSeq("compress/shutdown-check", check); err != nil {
		return err
	}
	s.running = false
	s.bus.Publish(event.Event{Topic: event.TopicCompressStop, Target: "compress", Detail: "compressor stopped"})
	return nil
}

func (s *Service) StopRecordValid() (bool, error) {
	var rec StopRecord
	ok, err := s.store.Latest("compress/stop", &rec)
	if err != nil {
		return false, err
	}
	if !ok {
		return false, nil
	}
	if s.feed == nil {
		return false, nil
	}
	return rec.ValveSeq == s.feed.CloseSequence(), nil
}
