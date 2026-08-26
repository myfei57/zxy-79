package console

import "net/http"

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	s.writeJSON(w, map[string]any{
		"status":   "ok",
		"service":  "biogas",
		"data_dir": s.deps.Store.Dir(),
	})
}
