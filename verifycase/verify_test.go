package verifycase

import (
	"testing"

	"biogas/internal/event"
	"biogas/internal/mem"
	"biogas/internal/store"
	"biogas/internal/vent"
)

func TestBgsAnalyzerBaselineFresh(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bus := event.New()
	memSvc := mem.NewService(st, bus)
	ventSvc := vent.NewService(st, bus, memSvc)
	if got := ventSvc.Decide(memSvc, 0.50); got != vent.DecisionFlare {
		t.Fatalf("uncalibrated 0.50 must flare, got %s", got)
	}
	if err := memSvc.Calibrate(0.10); err != nil {
		t.Fatal(err)
	}
	if got := ventSvc.Decide(memSvc, 0.50); got != vent.DecisionStore {
		t.Fatalf("decision must follow the recalibrated baseline, got %s", got)
	}
	keys, err := st.List("mem/analyzer")
	if err != nil {
		t.Fatal(err)
	}
	var analyzer mem.AnalyzerRecord
	if ok, err := st.Get(keys[len(keys)-1], &analyzer); err != nil || !ok {
		t.Fatalf("analyzer record must be readable: %v", err)
	}
	if analyzer.Revision != 1 {
		t.Fatalf("analyzer record must carry the calibration revision, got %d", analyzer.Revision)
	}
	decisionKeys, err := st.List("vent/decision")
	if err != nil {
		t.Fatal(err)
	}
	var decision vent.DecisionRecord
	if ok, err := st.Get(decisionKeys[len(decisionKeys)-1], &decision); err != nil || !ok {
		t.Fatalf("decision record must be readable: %v", err)
	}
	if decision.Baseline != 0.10 || decision.AnalyzerRev != 1 {
		t.Fatalf("decision must record the recalibrated baseline")
	}
}
