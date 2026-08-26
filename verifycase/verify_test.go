package verifycase

import (
	"testing"

	"biogas/internal/compress"
	"biogas/internal/desul"
	"biogas/internal/event"
	"biogas/internal/feed"
	"biogas/internal/mem"
	"biogas/internal/stir"
	"biogas/internal/store"
)

func TestBgsStopOrder(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bus := event.New()
	stirSvc := stir.NewService(st, bus)
	feedSvc := feed.NewService(st, bus, stirSvc)
	memSvc := mem.NewService(st, bus)
	desulSvc := desul.NewService(st, bus)
	compressSvc := compress.NewService(st, bus, desulSvc, memSvc)
	compressSvc.SetFeedValve(feedSvc)
	if err := stirSvc.PersistMix(); err != nil {
		t.Fatal(err)
	}
	if err := feedSvc.Start(); err != nil {
		t.Fatal(err)
	}
	if err := compressSvc.Stop(); err == nil {
		t.Fatalf("compressor must not stop while the feed valve is open")
	}
	if err := feedSvc.CloseValve(); err != nil {
		t.Fatal(err)
	}
	if err := compressSvc.Stop(); err != nil {
		t.Fatalf("compressor must stop after the feed valve closes: %v", err)
	}
	valid, err := compressSvc.StopRecordValid()
	if err != nil || !valid {
		t.Fatalf("stop record must reference the current valve close: %v", err)
	}
	checkKeys, err := st.List("compress/shutdown-check")
	if err != nil {
		t.Fatal(err)
	}
	var check compress.ShutdownCheck
	if ok, err := st.Get(checkKeys[len(checkKeys)-1], &check); err != nil || !ok {
		t.Fatalf("shutdown check record must be readable: %v", err)
	}
	if !check.Confirmed || check.ValveSeq == 0 {
		t.Fatalf("shutdown check must confirm the valve close sequence")
	}
	if err := feedSvc.Start(); err != nil {
		t.Fatal(err)
	}
	if err := feedSvc.CloseValve(); err != nil {
		t.Fatal(err)
	}
	if valid, _ := compressSvc.StopRecordValid(); valid {
		t.Fatalf("stop record must be stale after the valve closed again")
	}
}
