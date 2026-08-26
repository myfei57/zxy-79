package verifycase

import (
	"testing"

	"biogas/internal/digester"
	"biogas/internal/event"
	"biogas/internal/heat"
	"biogas/internal/stir"
	"biogas/internal/store"
)

func TestBgsSensorMapFresh(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bus := event.New()
	stirSvc := stir.NewService(st, bus)
	digesterSvc := digester.NewService(st, bus)
	heatSvc := heat.NewService(st, bus, stirSvc, digesterSvc)
	if err := digesterSvc.SetSensorTemp("s2", 30.5); err != nil {
		t.Fatal(err)
	}
	if err := digesterSvc.SetSensorTemp("s3", 47.0); err != nil {
		t.Fatal(err)
	}
	if err := digesterSvc.MoveProbe("zoneB", "s3"); err != nil {
		t.Fatal(err)
	}
	temp, err := heatSvc.ControlZone("zoneB")
	if err != nil {
		t.Fatal(err)
	}
	if temp != 47.0 {
		t.Fatalf("temperature control must follow the refreshed sensor map, got %v", temp)
	}
	keys, err := st.List("heat/map-refresh")
	if err != nil {
		t.Fatal(err)
	}
	var refresh heat.MapRefreshRecord
	if ok, err := st.Get(keys[len(keys)-1], &refresh); err != nil || !ok {
		t.Fatalf("map refresh record must be readable: %v", err)
	}
	if refresh.Revision != 2 {
		t.Fatalf("map refresh must record the new mapping revision, got %d", refresh.Revision)
	}
}
