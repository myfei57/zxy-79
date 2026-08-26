package feed

func (s *Service) LastAlkaliAt() string {
	var rec AlkaliRecord
	if ok, err := s.store.Latest("feed/alkali", &rec); err == nil && ok {
		return rec.At
	}
	return ""
}
