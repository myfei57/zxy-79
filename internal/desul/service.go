package desul

import (
	"sync"

	"biogas/internal/event"
	"biogas/internal/store"
)

type Status struct {
	Verified bool   `json:"verified"`
	CertID   string `json:"cert_id"`
}

type Service struct {
	store    *store.Store
	bus      *event.Bus
	mu       sync.Mutex
	verified bool
	cert     VerifiedRecord
}

func NewService(st *store.Store, bus *event.Bus) *Service {
	s := &Service{store: st, bus: bus}
	var rec VerifiedRecord
	if ok, err := st.Latest("desul/outlet", &rec); err == nil && ok && rec.Verified {
		s.verified = true
		s.cert = rec
	}
	return s
}

func (s *Service) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	return Status{Verified: s.verified, CertID: s.cert.CertID}
}
