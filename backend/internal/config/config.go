package config

import "os"

type Config struct {
	Addr string
}

func port() string {
	port := os.Getenv("PORT")
	if port == "" {
		port = "1323"
	}

	return port
}

func Load() (*Config, error) {
	return &Config{
		Addr: ":" + port(),
	}, nil
}
