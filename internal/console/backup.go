package console

import "net/http"

func (s *Server) backup(w http.ResponseWriter, r *http.Request) {
	snap, err := s.deps.Store.Snapshot()
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.writeJSON(w, map[string]any{"snapshot": snap})
}

func (s *Server) restore(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Snapshot map[string][]byte `json:"snapshot"`
	}
	if !s.readBody(w, r, &body) {
		return
	}
	if err := s.deps.Store.Restore(body.Snapshot); err != nil {
		s.writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	s.writeJSON(w, map[string]any{"ok": true, "restored": len(body.Snapshot)})
}
