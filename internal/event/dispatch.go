package event

func WireAudit(bus *Bus, handler Handler) error {
	topics := []string{
		TopicStirStart,
		TopicMixPersist,
		TopicHomogenize,
		TopicFeedStart,
		TopicFeedAlkali,
		TopicFeedValveClose,
		TopicHeatRamp,
		TopicHeatReheat,
		TopicHeatControl,
		TopicProbeMove,
		TopicPressureAlarm,
		TopicAlarmClear,
		TopicDesulVerify,
		TopicCompressStart,
		TopicCompressResume,
		TopicCompressStop,
		TopicValveOpen,
		TopicPressureRamp,
		TopicAnalyzerCalibrate,
		TopicFlareChange,
		TopicInletLatch,
		TopicInletRelease,
		TopicGasStore,
	}
	for _, topic := range topics {
		if _, err := bus.Subscribe(topic, handler); err != nil {
			return err
		}
	}
	return nil
}
