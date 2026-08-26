package digester

func (s *Service) seedSensors() {
	s.sensors = map[string]float64{
		"s1": 35.0,
		"s2": 41.0,
		"s3": 38.0,
	}
}

func (s *Service) seedMapping() {
	s.mapping = map[string]string{
		"zoneA": "s1",
		"zoneB": "s2",
		"zoneC": "s3",
	}
	s.mapRevision = 1
}

func (s *Service) SetSensorTemp(sensor string, temp float64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.sensors[sensor]; !ok {
		return ErrUnknownSensor
	}
	s.sensors[sensor] = temp
	return nil
}

func (s *Service) SensorTemp(sensor string) (float64, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	temp, ok := s.sensors[sensor]
	return temp, ok
}

func (s *Service) ZoneTemp(zone string) (float64, bool) {
	s.mu.Lock()
	sensor, ok := s.mapping[zone]
	s.mu.Unlock()
	if !ok {
		return 0, false
	}
	return s.SensorTemp(sensor)
}
