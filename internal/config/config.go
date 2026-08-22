package config

import "os"

type Config struct {
	Address        string
	WorkerCount    int
	CaptureDelayMS int
}

func Load() Config {
	c := Config{Address: "127.0.0.1:18080", WorkerCount: 3, CaptureDelayMS: 2}
	if v := os.Getenv("OBSERVATORY_ADDR"); v != "" {
		c.Address = v
	}
	return c
}
