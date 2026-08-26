package stir

func (s *Service) LastMixAt() string {
	var mix MixRecord
	if ok, err := s.store.Latest("stir/mix", &mix); err == nil && ok {
		return mix.At
	}
	return ""
}
