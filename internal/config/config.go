package config

import (
	"os"
	"strconv"
)

type Config struct {
	Address        string
	WorkerCount    int
	CaptureDelayMS int
}

func (c Config) EffectiveWorkerCount() int {
	if c.WorkerCount <= 0 {
		return 1
	}
	if c.WorkerCount > 32 {
		return 32
	}
	return c.WorkerCount
}

func Load() Config {
	c := Config{Address: "127.0.0.1:18080", WorkerCount: 3, CaptureDelayMS: 2}
	if v := os.Getenv("OBSERVATORY_ADDR"); v != "" {
		c.Address = v
	}
	if v := os.Getenv("OBSERVATORY_WORKERS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			c.WorkerCount = n
		}
	}
	if v := os.Getenv("OBSERVATORY_CAPTURE_DELAY_MS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			c.CaptureDelayMS = n
		}
	}
	return c
}
