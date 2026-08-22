package config

import (
	"os"
	"strconv"
)

type Config struct {
	Address        string
	WorkerCount    int
	CaptureDelayMS int
	RetentionYears int
}

func Load() Config {
	c := Config{Address: "127.0.0.1:18080", WorkerCount: 3, CaptureDelayMS: 2, RetentionYears: 3}
	if v := os.Getenv("OBSERVATORY_ADDR"); v != "" {
		c.Address = v
	}
	if v := os.Getenv("OBSERVATORY_RETENTION_YEARS"); v != "" {
		if years, err := strconv.Atoi(v); err == nil && years > 0 {
			c.RetentionYears = years
		}
	}
	return c
}
