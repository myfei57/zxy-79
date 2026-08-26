package config

const (
	DefaultListenAddr       = "127.0.0.1:8080"
	DefaultDataDir          = "data/runtime"
	DefaultTankVolume       = 1200.0
	DefaultMethaneThreshold = 0.55
	DefaultFeedRate         = 3.5
)

func (c *Config) ApplyDefaults() {
	if c.ListenAddr == "" {
		c.ListenAddr = DefaultListenAddr
	}
	if c.DataDir == "" {
		c.DataDir = DefaultDataDir
	}
	if c.TankVolume <= 0 {
		c.TankVolume = DefaultTankVolume
	}
	if c.MethaneThreshold <= 0 || c.MethaneThreshold >= 1 {
		c.MethaneThreshold = DefaultMethaneThreshold
	}
	if c.FeedRate <= 0 {
		c.FeedRate = DefaultFeedRate
	}
}
