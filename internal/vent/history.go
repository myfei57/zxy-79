package vent

func (s *Service) LastFlareAt() string {
	var rec LatchRecord
	if ok, err := s.store.Latest("vent/latch", &rec); err == nil && ok {
		return rec.At
	}
	return ""
}
