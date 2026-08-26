package gas

func (s *Service) LastStoreAt() string {
	var rec PressureRecord
	if ok, err := s.store.Latest("gas/pressure", &rec); err == nil && ok {
		return rec.At
	}
	return ""
}
