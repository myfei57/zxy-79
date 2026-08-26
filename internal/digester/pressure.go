package digester

import "biogas/internal/event"

func (s *Service) RaisePressureAlarm() error {
	s.mu.Lock()
	already := s.alarm
	s.alarm = true
	s.mu.Unlock()
	if already {
		return nil
	}
	if s.inlet != nil {
		if err := s.inlet.EngageInletLatch(); err != nil {
			return err
		}
	}
	s.bus.Publish(event.Event{Topic: event.TopicPressureAlarm, Target: "digester", Detail: "pressure alarm raised"})
	return nil
}
