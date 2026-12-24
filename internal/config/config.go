package config

import "time"

type Config struct {
	Token           string
	Username        string
	Tray            bool
	RefreshInterval time.Duration
	JSON            bool
	Plain           bool
	Year            int
	Month           int
	ShowVersion     bool

	PlanName        string
	IncludedLimit   float64
	AdditionalLimit float64
}

func Default() Config {
	return Config{
		RefreshInterval: 5 * time.Minute,
	}
}
