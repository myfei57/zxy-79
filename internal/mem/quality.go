package mem

type QualityRecord struct {
	Raw         float64 `json:"raw"`
	Methane     float64 `json:"methane"`
	Rate        float64 `json:"rate"`
	OK          bool    `json:"ok"`
	AnalyzerRev int     `json:"analyzer_revision"`
	At          string  `json:"at"`
}

func (s *Service) Quality(raw float64) Quality {
	methane := s.Methane(raw)
	rate := s.UpgradeRate(raw)
	rev := s.AnalyzerRevision()
	quality := Quality{
		Raw:         raw,
		Methane:     methane,
		Rate:        rate,
		OK:          methane >= methaneThreshold,
		AnalyzerRev: rev,
	}
	_, _ = s.store.PutSeq("mem/quality", QualityRecord{
		Raw:         raw,
		Methane:     methane,
		Rate:        rate,
		OK:          quality.OK,
		AnalyzerRev: rev,
		At:          memStamp(),
	})
	return quality
}
