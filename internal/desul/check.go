package desul

import (
	"errors"

	"biogas/internal/event"
	"biogas/internal/store"
)

var ErrOutletUnverified = errors.New("desulfurization outlet is not verified")

type VerifiedRecord struct {
	Verified bool    `json:"verified"`
	CertID   string  `json:"cert_id"`
	Quality  float64 `json:"quality"`
	At       string  `json:"at"`
}

func (s *Service) Verify() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec := VerifiedRecord{Verified: true, CertID: store.NewID(), Quality: 0.999, At: desulStamp()}
	if _, err := s.store.PutSeq("desul/outlet", rec); err != nil {
		return err
	}
	s.verified = true
	s.cert = rec
	s.bus.Publish(event.Event{Topic: event.TopicDesulVerify, Target: "desul", Detail: "outlet quality verified"})
	return nil
}

func (s *Service) RequireVerified() (VerifiedRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.verified {
		return s.cert, nil
	}
	var rec VerifiedRecord
	ok, err := s.store.Latest("desul/outlet", &rec)
	if err != nil {
		return rec, err
	}
	if !ok || !rec.Verified {
		return rec, ErrOutletUnverified
	}
	s.verified = true
	s.cert = rec
	return rec, nil
}

func (s *Service) CertCurrent(certID string) bool {
	rec, err := s.RequireVerified()
	if err != nil {
		return false
	}
	return rec.CertID == certID
}
