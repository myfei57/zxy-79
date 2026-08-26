package desul

func (s *Service) LastVerifiedAt() string {
	var rec VerifiedRecord
	if ok, err := s.store.Latest("desul/outlet", &rec); err == nil && ok {
		return rec.At
	}
	return ""
}
