package compress

func (s *Service) Ramp() error {
	return s.mem.Pressurize()
}

func (s *Service) ResumeRamp() error {
	return s.mem.Repressurize()
}
