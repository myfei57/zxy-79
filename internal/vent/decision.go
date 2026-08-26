package vent

type DecisionRecord struct {
	Decision    string  `json:"decision"`
	Raw         float64 `json:"raw"`
	Baseline    float64 `json:"baseline"`
	AnalyzerRev int     `json:"analyzer_revision"`
	At          string  `json:"at"`
}

func (s *Service) Decide(mem AnalyzerSource, raw float64) string {
	rev := mem.AnalyzerRevision()
	if rev != s.analyzerRev {
		s.analyzerRev = rev
		s.baseline = mem.AnalyzerOffset()
	}
	rate := (raw + s.baseline) / 0.55 * 100
	decision := DecisionFlare
	if rate >= 100 {
		decision = DecisionStore
	}
	_, _ = s.store.PutSeq("vent/decision", DecisionRecord{
		Decision:    decision,
		Raw:         raw,
		Baseline:    s.baseline,
		AnalyzerRev: s.analyzerRev,
		At:          ventStamp(),
	})
	return decision
}
