package console

import "net/http"

func (s *Server) opFeedStart(w http.ResponseWriter, r *http.Request) {
	s.execute(w, r, operation{target: "feed/start", detail: "start feed line", run: func() (any, error) {
		err := s.deps.Feed.Start()
		if err == nil {
			err = s.deps.Plan.RecordDose(s.deps.Config.FeedRate)
		}
		return s.deps.Feed.Status(), err
	}})
}

func (s *Server) opFeedRestart(w http.ResponseWriter, r *http.Request) {
	s.execute(w, r, operation{target: "feed/restart", detail: "restart feed after reboot", run: func() (any, error) {
		err := s.deps.Feed.StartAfterRestart()
		if err == nil {
			err = s.deps.Plan.RecordDose(s.deps.Config.FeedRate)
		}
		return s.deps.Feed.Status(), err
	}})
}

func (s *Server) opFeedAlkali(w http.ResponseWriter, r *http.Request) {
	s.execute(w, r, operation{target: "feed/alkali", detail: "apply alkali dose", run: func() (any, error) {
		err := s.deps.Feed.Alkali()
		return s.deps.Feed.Status(), err
	}})
}

func (s *Server) opFeedClose(w http.ResponseWriter, r *http.Request) {
	s.execute(w, r, operation{target: "feed/close", detail: "close feed valve", run: func() (any, error) {
		err := s.deps.Feed.CloseValve()
		return s.deps.Feed.Status(), err
	}})
}

func (s *Server) opStirStart(w http.ResponseWriter, r *http.Request) {
	s.execute(w, r, operation{target: "stir/start", detail: "start stirrer", run: func() (any, error) {
		err := s.deps.Stir.Start()
		return s.deps.Stir.Status(), err
	}})
}

func (s *Server) opStirPersist(w http.ResponseWriter, r *http.Request) {
	s.execute(w, r, operation{target: "stir/persist-mix", detail: "persist mixing state", run: func() (any, error) {
		err := s.deps.Stir.PersistMix()
		return s.deps.Stir.Status(), err
	}})
}

func (s *Server) opStirHomogenize(w http.ResponseWriter, r *http.Request) {
	s.execute(w, r, operation{target: "stir/homogenize", detail: "homogenize tank", run: func() (any, error) {
		err := s.deps.Stir.Homogenize()
		return s.deps.Stir.Status(), err
	}})
}

func (s *Server) opHeatRamp(w http.ResponseWriter, r *http.Request) {
	s.execute(w, r, operation{target: "heater/ramp", detail: "ramp heater", run: func() (any, error) {
		err := s.deps.Heat.Ramp()
		return s.deps.Heat.Status(), err
	}})
}

func (s *Server) opHeatReheat(w http.ResponseWriter, r *http.Request) {
	s.execute(w, r, operation{target: "heater/reheat", detail: "reheat tank", run: func() (any, error) {
		err := s.deps.Heat.Reheat()
		return s.deps.Heat.Status(), err
	}})
}

func (s *Server) opHeatControl(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Zone string `json:"zone"`
	}
	if !s.readBody(w, r, &body) {
		return
	}
	s.execute(w, r, operation{target: "heater/control", detail: "control zone " + body.Zone, run: func() (any, error) {
		temp, err := s.deps.Heat.ControlZone(body.Zone)
		return map[string]any{"zone": body.Zone, "temp": temp}, err
	}})
}

func (s *Server) opProbeMove(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Zone   string `json:"zone"`
		Sensor string `json:"sensor"`
	}
	if !s.readBody(w, r, &body) {
		return
	}
	s.execute(w, r, operation{target: "digester/probe", detail: "move probe " + body.Zone, run: func() (any, error) {
		err := s.deps.Digester.MoveProbe(body.Zone, body.Sensor)
		return s.deps.Digester.Status(), err
	}})
}

func (s *Server) opSetSensorTemp(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Sensor string  `json:"sensor"`
		Temp   float64 `json:"temp"`
	}
	if !s.readBody(w, r, &body) {
		return
	}
	s.execute(w, r, operation{target: "digester/sensor", detail: "set sensor " + body.Sensor, run: func() (any, error) {
		err := s.deps.Digester.SetSensorTemp(body.Sensor, body.Temp)
		return s.deps.Digester.Status(), err
	}})
}

func (s *Server) opAlarmRaise(w http.ResponseWriter, r *http.Request) {
	s.execute(w, r, operation{target: "digester/alarm", detail: "raise pressure alarm", run: func() (any, error) {
		err := s.deps.Digester.RaisePressureAlarm()
		return s.deps.Digester.Status(), err
	}})
}

func (s *Server) opAlarmClear(w http.ResponseWriter, r *http.Request) {
	s.execute(w, r, operation{target: "digester/clear", detail: "clear pressure alarm", run: func() (any, error) {
		err := s.deps.Digester.ClearPressureAlarm()
		return s.deps.Digester.Status(), err
	}})
}

func (s *Server) opDesulVerify(w http.ResponseWriter, r *http.Request) {
	s.execute(w, r, operation{target: "desul/verify", detail: "verify desulfurization outlet", run: func() (any, error) {
		err := s.deps.Desul.Verify()
		return s.deps.Desul.Status(), err
	}})
}

func (s *Server) opCompressStart(w http.ResponseWriter, r *http.Request) {
	s.execute(w, r, operation{target: "compress/start", detail: "start compressor", run: func() (any, error) {
		err := s.deps.Compress.Start()
		return s.deps.Compress.Status(), err
	}})
}

func (s *Server) opCompressResume(w http.ResponseWriter, r *http.Request) {
	s.execute(w, r, operation{target: "compress/resume", detail: "resume compressor", run: func() (any, error) {
		err := s.deps.Compress.Resume()
		return s.deps.Compress.Status(), err
	}})
}

func (s *Server) opCompressRamp(w http.ResponseWriter, r *http.Request) {
	s.execute(w, r, operation{target: "compress/ramp", detail: "ramp compressor output", run: func() (any, error) {
		err := s.deps.Compress.Ramp()
		return s.deps.Compress.Status(), err
	}})
}

func (s *Server) opCompressResumeRamp(w http.ResponseWriter, r *http.Request) {
	s.execute(w, r, operation{target: "compress/resume-ramp", detail: "resume pressure ramp", run: func() (any, error) {
		err := s.deps.Compress.ResumeRamp()
		return s.deps.Compress.Status(), err
	}})
}

func (s *Server) opCompressStop(w http.ResponseWriter, r *http.Request) {
	s.execute(w, r, operation{target: "compress/stop", detail: "stop compressor", run: func() (any, error) {
		err := s.deps.Compress.Stop()
		return s.deps.Compress.Status(), err
	}})
}

func (s *Server) opMemValve(w http.ResponseWriter, r *http.Request) {
	s.execute(w, r, operation{target: "mem/valve", detail: "open product valve", run: func() (any, error) {
		err := s.deps.Mem.OpenValve()
		return s.deps.Mem.Status(), err
	}})
}

func (s *Server) opMemCloseValve(w http.ResponseWriter, r *http.Request) {
	s.execute(w, r, operation{target: "mem/close-valve", detail: "close product valve", run: func() (any, error) {
		err := s.deps.Mem.CloseValve()
		return s.deps.Mem.Status(), err
	}})
}

func (s *Server) opMemCalibrate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Offset float64 `json:"offset"`
	}
	if !s.readBody(w, r, &body) {
		return
	}
	s.execute(w, r, operation{target: "mem/calibrate", detail: "calibrate analyzer", run: func() (any, error) {
		err := s.deps.Mem.Calibrate(body.Offset)
		return s.deps.Mem.Status(), err
	}})
}

func (s *Server) opMemSample(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Raw float64 `json:"raw"`
	}
	if !s.readBody(w, r, &body) {
		return
	}
	s.execute(w, r, operation{target: "mem/sample", detail: "analyze methane sample", run: func() (any, error) {
		return s.deps.Mem.Quality(body.Raw), nil
	}})
}

func (s *Server) opVentReconcile(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Raw float64 `json:"raw"`
	}
	if !s.readBody(w, r, &body) {
		return
	}
	s.execute(w, r, operation{target: "vent/reconcile", detail: "reconcile flare latch", run: func() (any, error) {
		err := s.deps.Vent.Reconcile(s.deps.Mem, body.Raw)
		return map[string]any{"flaring": s.deps.Vent.Flaring(), "status": s.deps.Vent.Status()}, err
	}})
}

func (s *Server) opGasStore(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Volume float64 `json:"volume"`
	}
	if !s.readBody(w, r, &body) {
		return
	}
	s.execute(w, r, operation{target: "gas/store", detail: "store biogas", run: func() (any, error) {
		err := s.deps.Gas.StoreGas(body.Volume)
		return s.deps.Gas.Status(), err
	}})
}

func (s *Server) opGasRelease(w http.ResponseWriter, r *http.Request) {
	s.execute(w, r, operation{target: "gas/release", detail: "release inlet latch", run: func() (any, error) {
		err := s.deps.Gas.ReleaseInlet()
		return s.deps.Gas.Status(), err
	}})
}
