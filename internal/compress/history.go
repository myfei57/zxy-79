package compress

func (s *Service) LastStopAt() string {
	var rec StopRecord
	if ok, err := s.store.Latest("compress/stop", &rec); err == nil && ok {
		return rec.At
	}
	return ""
}
