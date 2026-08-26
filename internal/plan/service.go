package plan

import (
	"errors"
	"time"

	"biogas/internal/store"
)

var ErrNoLastRun = errors.New("no previous feed run")

type DoseRecord struct {
	Volume float64 `json:"volume"`
	At     string  `json:"at"`
}

type Service struct {
	store *store.Store
}

func NewService(st *store.Store) *Service {
	return &Service{store: st}
}

func (s *Service) HoursSince(lastRun string) (float64, error) {
	if lastRun == "" {
		return 0, ErrNoLastRun
	}
	t, err := time.Parse(time.RFC3339Nano, lastRun)
	if err != nil {
		return 0, err
	}
	hours := time.Since(t).Hours()
	if hours < 0 {
		hours = 0
	}
	return hours, nil
}

func (s *Service) DueVolume(lastRun string, tankVolume, feedRate float64) (float64, error) {
	hours, err := s.HoursSince(lastRun)
	if err != nil {
		return 0, err
	}
	volume := hours * feedRate
	if volume > tankVolume {
		volume = tankVolume
	}
	return volume, nil
}

func (s *Service) WindowOK(lastRun string, interval float64) (bool, error) {
	hours, err := s.HoursSince(lastRun)
	if err != nil {
		return false, err
	}
	return hours >= interval, nil
}

func (s *Service) RecordDose(volume float64) error {
	_, err := s.store.PutSeq("plan/dose", DoseRecord{Volume: volume, At: store.NowStamp()})
	return err
}

func (s *Service) DoseHistory(limit int) ([]DoseRecord, error) {
	keys, err := s.store.List("plan/dose")
	if err != nil {
		return nil, err
	}
	if limit > 0 && len(keys) > limit {
		keys = keys[len(keys)-limit:]
	}
	records := make([]DoseRecord, 0, len(keys))
	for _, key := range keys {
		var rec DoseRecord
		ok, err := s.store.Get(key, &rec)
		if err != nil {
			return nil, err
		}
		if ok {
			records = append(records, rec)
		}
	}
	return records, nil
}
