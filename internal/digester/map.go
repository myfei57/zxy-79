package digester

import "biogas/internal/event"

func (s *Service) MoveProbe(zone, sensor string) error {
	if err := s.validateMove(zone, sensor); err != nil {
		return err
	}
	s.mu.Lock()
	s.mapping[zone] = sensor
	s.mapRevision++
	snapshot := s.mappingCopy()
	s.mu.Unlock()
	if err := s.persistMapping(snapshot); err != nil {
		return err
	}
	s.bus.Publish(event.Event{Topic: event.TopicProbeMove, Target: "digester", Detail: zone + " -> " + sensor})
	return nil
}

func (s *Service) validateMove(zone, sensor string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.sensors[sensor]; !ok {
		return ErrUnknownSensor
	}
	if _, ok := s.mapping[zone]; !ok {
		return ErrUnknownZone
	}
	return nil
}

func (s *Service) persistMapping(snapshot map[string]string) error {
	return s.store.Put("digester/map", snapshot)
}

func (s *Service) SensorMap() map[string]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.mappingCopy()
}

func (s *Service) MapRevision() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.mapRevision
}

func (s *Service) mappingCopy() map[string]string {
	out := make(map[string]string, len(s.mapping))
	for k, v := range s.mapping {
		out[k] = v
	}
	return out
}
