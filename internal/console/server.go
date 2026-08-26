package console

import (
	"net/http"

	"biogas/internal/audit"
	"biogas/internal/compress"
	"biogas/internal/config"
	"biogas/internal/desul"
	"biogas/internal/digester"
	"biogas/internal/feed"
	"biogas/internal/gas"
	"biogas/internal/heat"
	"biogas/internal/mem"
	"biogas/internal/plan"
	"biogas/internal/stir"
	"biogas/internal/store"
	"biogas/internal/vent"
)

type Deps struct {
	Config   *config.Config
	Store    *store.Store
	Stir     *stir.Service
	Feed     *feed.Service
	Heat     *heat.Service
	Digester *digester.Service
	Compress *compress.Service
	Desul    *desul.Service
	Mem      *mem.Service
	Plan     *plan.Service
	Vent     *vent.Service
	Gas      *gas.Service
	Audit    *audit.Service
}

type Server struct {
	deps   Deps
	router http.Handler
}

func NewServer(deps Deps) *Server {
	s := &Server{deps: deps}
	s.router = s.routes()
	return s
}

func (s *Server) Routes() http.Handler {
	return s.router
}
