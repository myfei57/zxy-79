package console

import "net/http"

func (s *Server) state(w http.ResponseWriter, r *http.Request) {
	count, err := s.deps.Store.Count("audit")
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	counts := make(map[string]int)
	for _, prefix := range []string{"stir/run", "stir/mix", "feed/run", "heat/ramp", "compress/run", "mem/press", "vent/latch", "gas/pressure"} {
		if n, err := s.deps.Store.Count(prefix); err == nil {
			counts[prefix] = n
		}
	}
	lastRun := s.deps.Feed.Status().LastRun
	hours, _ := s.deps.Plan.HoursSince(lastRun)
	due, _ := s.deps.Plan.DueVolume(lastRun, s.deps.Config.TankVolume, s.deps.Config.FeedRate)
	windowOK, _ := s.deps.Plan.WindowOK(lastRun, 24)
	doses, _ := s.deps.Plan.DoseHistory(0)
	s.writeJSON(w, map[string]any{
		"stir":           s.deps.Stir.Status(),
		"feed":           s.deps.Feed.Status(),
		"heat":           s.deps.Heat.Status(),
		"digester":       s.deps.Digester.Status(),
		"compress":       s.deps.Compress.Status(),
		"desul":          s.deps.Desul.Status(),
		"mem":            s.deps.Mem.Status(),
		"vent":           s.deps.Vent.Status(),
		"gas":            s.deps.Gas.Status(),
		"zone_temps":     s.zoneTemps(),
		"audit_count":    count,
		"history_counts": counts,
		"plan": map[string]any{
			"hours_since_feed": hours,
			"due_volume":       due,
			"window_ok":        windowOK,
			"dose_count":       len(doses),
		},
		"timestamps": map[string]any{
			"last_mix":      s.deps.Stir.LastMixAt(),
			"last_alkali":   s.deps.Feed.LastAlkaliAt(),
			"last_ramp":     s.deps.Heat.LastRampAt(),
			"last_stop":     s.deps.Compress.LastStopAt(),
			"last_verified": s.deps.Desul.LastVerifiedAt(),
			"last_flare":    s.deps.Vent.LastFlareAt(),
			"last_store":    s.deps.Gas.LastStoreAt(),
		},
		"config": map[string]any{
			"listen_addr":       s.deps.Config.ListenAddr,
			"tank_volume":       s.deps.Config.TankVolume,
			"methane_threshold": s.deps.Config.MethaneThreshold,
			"feed_rate":         s.deps.Config.FeedRate,
		},
	})
}

func (s *Server) zoneTemps() map[string]float64 {
	temps, err := s.deps.Heat.ControlAll()
	if err != nil {
		return map[string]float64{}
	}
	return temps
}
