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
	s.mu.Lock()
	defer s.mu.Unlock()
	rec := StopRecord{Stopped: true, At: compressStamp()}
	if _, err := s.store.PutSeq("compress/stop", rec); err != nil {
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
