package vent

type DecisionRecord struct {
	Decision    string  `json:"decision"`
	Raw         float64 `json:"raw"`
	Baseline    float64 `json:"baseline"`
	AnalyzerRev int     `json:"analyzer_revision"`
	At          string  `json:"at"`
}

func (s *Service) Decide(mem AnalyzerSource, raw float64) string {
	rate := (raw + s.baseline) / 0.55 * 100
	if rate >= 100 {
		return DecisionStore
	}
	return DecisionFlare
}
