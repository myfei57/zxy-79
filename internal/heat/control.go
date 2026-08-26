package heat

import (
	"errors"

	"biogas/internal/event"
)

var (
	ErrUnknownZone   = errors.New("unknown temperature zone")
	ErrUnknownSensor = errors.New("unknown temperature sensor")
)

type MapRefreshRecord struct {
	Revision int    `json:"revision"`
	Zone     string `json:"zone"`
	At       string `json:"at"`
}

func (s *Service) ControlZone(zone string) (float64, error) {
	s.mu.Lock()
	rev := s.zones.MapRevision()
	if rev != s.cachedRev {
		s.cachedRev = rev
		s.cachedMap = s.zones.SensorMap()
		s.recordRefresh(zone)
	}
	sensor, ok := s.cachedMap[zone]
	s.mu.Unlock()
	if !ok {
		return 0, ErrUnknownZone
	}
	temp, ok := s.zones.SensorTemp(sensor)
	if !ok {
		return 0, ErrUnknownSensor
	}
	s.bus.Publish(event.Event{Topic: event.TopicHeatControl, Target: zone, Detail: sensor})
	return temp, nil
}

func (s *Service) ControlAll() (map[string]float64, error) {
	s.mu.Lock()
	rev := s.zones.MapRevision()
	if rev != s.cachedRev {
		s.cachedRev = rev
		s.cachedMap = s.zones.SensorMap()
		s.recordRefresh("all")
	}
	zones := make([]string, 0, len(s.cachedMap))
	for zone := range s.cachedMap {
		zones = append(zones, zone)
	}
	s.mu.Unlock()
	out := make(map[string]float64, len(zones))
	for _, zone := range zones {
		temp, err := s.ControlZone(zone)
		if err != nil {
			return nil, err
		}
		out[zone] = temp
	}
	return out, nil
}

func (s *Service) recordRefresh(zone string) {
	_, _ = s.store.PutSeq("heat/map-refresh", MapRefreshRecord{Revision: s.cachedRev, Zone: zone, At: heatStamp()})
}
