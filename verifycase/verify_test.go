package verifycase

import (
	"testing"

	"biogas/internal/digester"
	"biogas/internal/event"
	"biogas/internal/gas"
	"biogas/internal/store"
)

func TestBgsDigesterLatchRelease(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bus := event.New()
	digesterSvc := digester.NewService(st, bus)
	gasSvc := gas.NewService(st, bus)
	digesterSvc.SetInlet(gasSvc)
	if err := digesterSvc.RaisePressureAlarm(); err != nil {
		t.Fatal(err)
	}
	if gasSvc.InletOpen() {
		t.Fatalf("inlet must be latched while the pressure alarm is active")
	}
	if err := digesterSvc.ClearPressureAlarm(); err != nil {
		t.Fatal(err)
	}
	if !gasSvc.InletOpen() {
		t.Fatalf("inlet latch must release after the pressure alarm clears")
	}
	latchKeys, err := st.List("gas/latch")
	if err != nil {
		t.Fatal(err)
	}
	var latch gas.LatchRecord
	if ok, err := st.Get(latchKeys[len(latchKeys)-1], &latch); err != nil || !ok {
		t.Fatalf("gas latch record must be readable: %v", err)
	}
	if !latch.Open || latch.Seq == 0 {
		t.Fatalf("release must record the open latch with a sequence")
	}
	clearKeys, err := st.List("digester/clear")
	if err != nil {
		t.Fatal(err)
	}
	var clear digester.ClearRecord
	if ok, err := st.Get(clearKeys[len(clearKeys)-1], &clear); err != nil || !ok {
		t.Fatalf("clear record must be readable: %v", err)
	}
	if clear.LatchSeq == 0 {
		t.Fatalf("clear record must reference the latch sequence")
	}
}
