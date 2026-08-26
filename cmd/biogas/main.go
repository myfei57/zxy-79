package main

import (
	"log"
	"net/http"

	"biogas/internal/audit"
	"biogas/internal/compress"
	"biogas/internal/config"
	"biogas/internal/console"
	"biogas/internal/desul"
	"biogas/internal/digester"
	"biogas/internal/event"
	"biogas/internal/feed"
	"biogas/internal/gas"
	"biogas/internal/heat"
	"biogas/internal/mem"
	"biogas/internal/plan"
	"biogas/internal/stir"
	"biogas/internal/store"
	"biogas/internal/vent"
)

func main() {
	cfg, err := config.Load("data/biogas.json")
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	st, err := store.New(cfg.DataDir)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	bus := event.New()
	stirSvc := stir.NewService(st, bus)
	feedSvc := feed.NewService(st, bus, stirSvc)
	digesterSvc := digester.NewService(st, bus)
	heatSvc := heat.NewService(st, bus, stirSvc, digesterSvc)
	desulSvc := desul.NewService(st, bus)
	memSvc := mem.NewService(st, bus)
	planSvc := plan.NewService(st)
	compressSvc := compress.NewService(st, bus, desulSvc, memSvc)
	ventSvc := vent.NewService(st, bus, memSvc)
	gasSvc := gas.NewService(st, bus)
	digesterSvc.SetInlet(gasSvc)
	compressSvc.SetFeedValve(feedSvc)
	auditSvc := audit.NewService(st)
	if err := event.WireAudit(bus, auditSvc.Handle); err != nil {
		log.Fatalf("wire audit: %v", err)
	}
	api := console.NewServer(console.Deps{
		Config:   cfg,
		Store:    st,
		Stir:     stirSvc,
		Feed:     feedSvc,
		Heat:     heatSvc,
		Digester: digesterSvc,
		Compress: compressSvc,
		Desul:    desulSvc,
		Mem:      memSvc,
		Plan:     planSvc,
		Vent:     ventSvc,
		Gas:      gasSvc,
		Audit:    auditSvc,
	})
	log.Printf("biogas console listening on %s", cfg.ListenAddr)
	if err := http.ListenAndServe(cfg.ListenAddr, api.Routes()); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
