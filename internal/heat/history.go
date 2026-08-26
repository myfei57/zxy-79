package heat

func (s *Service) LastRampAt() string {
	var rec RampRecord
	if ok, err := s.store.Latest("heat/ramp", &rec); err == nil && ok {
		return rec.At
	}
	return ""
}
