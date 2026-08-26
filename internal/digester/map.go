package digester

import "biogas/internal/event"

func (s *Service) MoveProbe(zone, sensor string) error {
	s.mu.Lock()
	s.mapping[zone] = sensor
	s.mu.Unlock()
	s.bus.Publish(event.Event{Topic: event.TopicProbeMove, Target: "digester", Detail: zone + " -> " + sensor})
	return nil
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
