package config

import "os"

type Config struct {
	Addr    string
	DataDir string
	WebDir  string
}

func Load() (Config, error) {
	cfg := Config{
		Addr:    envOr("GENSET_ADDR", "127.0.0.1:8080"),
		DataDir: envOr("GENSET_DATA", "data"),
		WebDir:  envOr("GENSET_WEB", "web"),
	}
	if err := Validate(cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func envOr(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
