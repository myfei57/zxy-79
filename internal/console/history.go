package console

import "net/http"

func (s *Server) history(w http.ResponseWriter, r *http.Request) {
	limit := 20
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if parsed, err := parseLimit(raw); err == nil {
			limit = parsed
		}
	}
	prefixes := []string{
		"stir/run",
		"stir/mix",
		"stir/homogenize",
		"feed/run",
		"feed/run-restart",
		"feed/valve",
		"feed/alkali",
		"heat/ramp",
		"heat/reheat",
		"compress/run",
		"compress/resume",
		"compress/stop",
		"desul/outlet",
		"mem/valve",
		"mem/press",
		"mem/press-restart",
		"mem/analyzer",
		"vent/latch",
		"gas/latch",
		"gas/pressure",
		"plan/dose",
		"audit",
	}
	groups := make(map[string][]map[string]any)
	for _, prefix := range prefixes {
		keys, err := s.deps.Store.List(prefix)
		if err != nil {
			s.writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		start := 0
		if len(keys) > limit {
			start = len(keys) - limit
		}
		items := make([]map[string]any, 0, len(keys)-start)
		for _, key := range keys[start:] {
			var raw map[string]any
			ok, err := s.deps.Store.Get(key, &raw)
			if err != nil {
				s.writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			if ok {
				raw["_key"] = key
				items = append(items, raw)
			}
		}
		groups[prefix] = items
	}
	s.writeJSON(w, map[string]any{"groups": groups})
}
