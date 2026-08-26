package console

import (
	"encoding/json"
	"net/http"
	"strconv"
)

func (s *Server) writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}

func (s *Server) writeError(w http.ResponseWriter, status int, message string) {
	w.WriteHeader(status)
	s.writeJSON(w, map[string]any{"ok": false, "error": message})
}

func (s *Server) readBody(w http.ResponseWriter, r *http.Request, out any) bool {
	if r.Body == nil {
		return true
	}
	defer r.Body.Close()
	if err := json.NewDecoder(r.Body).Decode(out); err != nil {
		s.writeError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return false
	}
	return true
}

func parseLimit(raw string) (int, error) {
	return strconv.Atoi(raw)
}

type operation struct {
	target string
	detail string
	run    func() (any, error)
}

func (s *Server) execute(w http.ResponseWriter, r *http.Request, op operation) {
	value, err := op.run()
	if err != nil {
		s.writeError(w, http.StatusConflict, err.Error())
		return
	}
	if err := s.deps.Audit.Log("api."+op.target, op.target, op.detail); err != nil {
		s.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.writeJSON(w, map[string]any{"ok": true, "result": value})
}
