package console

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (s *Server) routes() http.Handler {
	r := chi.NewRouter()
	r.Get("/api/health", s.health)
	r.Get("/api/state", s.state)
	r.Get("/api/records", s.records)
	r.Get("/api/history", s.history)
	r.Get("/api/store/backup", s.backup)
	r.Post("/api/store/restore", s.restore)
	r.Post("/api/feed/start", s.opFeedStart)
	r.Post("/api/feed/restart", s.opFeedRestart)
	r.Post("/api/feed/alkali", s.opFeedAlkali)
	r.Post("/api/feed/close", s.opFeedClose)
	r.Post("/api/stir/start", s.opStirStart)
	r.Post("/api/stir/persist-mix", s.opStirPersist)
	r.Post("/api/stir/homogenize", s.opStirHomogenize)
	r.Post("/api/heater/ramp", s.opHeatRamp)
	r.Post("/api/heater/reheat", s.opHeatReheat)
	r.Post("/api/heater/control", s.opHeatControl)
	r.Post("/api/digester/probe", s.opProbeMove)
	r.Post("/api/digester/sensor", s.opSetSensorTemp)
	r.Post("/api/digester/alarm", s.opAlarmRaise)
	r.Post("/api/digester/clear", s.opAlarmClear)
	r.Post("/api/desul/verify", s.opDesulVerify)
	r.Post("/api/compress/start", s.opCompressStart)
	r.Post("/api/compress/resume", s.opCompressResume)
	r.Post("/api/compress/ramp", s.opCompressRamp)
	r.Post("/api/compress/resume-ramp", s.opCompressResumeRamp)
	r.Post("/api/compress/stop", s.opCompressStop)
	r.Post("/api/mem/valve", s.opMemValve)
	r.Post("/api/mem/close-valve", s.opMemCloseValve)
	r.Post("/api/mem/calibrate", s.opMemCalibrate)
	r.Post("/api/mem/sample", s.opMemSample)
	r.Post("/api/vent/reconcile", s.opVentReconcile)
	r.Post("/api/gas/store", s.opGasStore)
	r.Post("/api/gas/release", s.opGasRelease)
	r.Get("/", s.page("overview.html"))
	r.Get("/operations.html", s.page("operations.html"))
	r.Get("/records.html", s.page("records.html"))
	r.Handle("/web/*", http.StripPrefix("/web/", http.FileServer(http.Dir("web"))))
	return r
}
