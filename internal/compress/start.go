package compress

import (
	"biogas/internal/desul"
	"biogas/internal/event"
)

func (s *Service) Start() error {
	cert, err := s.desul.RequireVerified()
	if err != nil {
		return err
	}
	return s.setRunning("compress/run", cert)
}

func (s *Service) Resume() error {
	cert, err := s.desul.RequireVerified()
	if err != nil {
		return err
	}
	rec, ok, err := s.lastRunRecord()
	if err != nil {
		return err
	}
	if ok && !s.desul.CertCurrent(rec.CertID) {
		return ErrStaleCert
	}
	return s.setRunning("compress/resume", cert)
}

func (s *Service) setRunning(prefix string, cert desul.VerifiedRecord) error {
	if cert.CertID == "" {
		return ErrEmptyCert
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	rec := RunRecord{Running: true, CertID: cert.CertID, At: compressStamp()}
	if _, err := s.store.PutSeq(prefix, rec); err != nil {
		return err
	}
	s.running = true
	s.bus.Publish(event.Event{Topic: event.TopicCompressStart, Target: "compress", Detail: "compressor running"})
	return nil
}

func (s *Service) lastRunRecord() (RunRecord, bool, error) {
	var rec RunRecord
	found, err := s.store.Latest("compress/run", &rec)
	if err != nil {
		return rec, false, err
	}
	if found {
		return rec, true, nil
	}
	found, err = s.store.Latest("compress/resume", &rec)
	return rec, found, err
}
