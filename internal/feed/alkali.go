package feed

import "biogas/internal/event"

type DoseManifest struct {
	LastCycle int `json:"last_cycle"`
	DoseCount int `json:"dose_count"`
}

type PHRecord struct {
	Cycle int     `json:"cycle"`
	PH    float64 `json:"ph"`
	At    string  `json:"at"`
}

func (s *Service) Alkali() error {
	cycle := s.stir.HomogenizeCycle()
	if cycle == 0 {
		return ErrNotHomogenized
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	rec := AlkaliRecord{Dosed: true, Cycle: cycle, At: feedStamp()}
	if _, err := s.store.PutSeq("feed/alkali", rec); err != nil {
		return err
	}
	manifest := DoseManifest{LastCycle: cycle}
	if ok, err := s.store.Get("feed/dose-manifest", &manifest); err == nil && ok {
		manifest.LastCycle = cycle
		manifest.DoseCount++
	} else {
		manifest.DoseCount = 1
	}
	if err := s.store.Put("feed/dose-manifest", manifest); err != nil {
		return err
	}
	_, _ = s.store.PutSeq("feed/ph", PHRecord{Cycle: cycle, PH: 6.9, At: feedStamp()})
	s.bus.Publish(event.Event{Topic: event.TopicFeedAlkali, Target: "feed", Detail: "alkali dose applied"})
	return nil
}
