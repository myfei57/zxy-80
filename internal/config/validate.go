package config

import "errors"

func Validate(cfg Config) error {
	if cfg.Addr == "" {
		return errors.New("addr is empty")
	}
	if cfg.DataDir == "" {
		return errors.New("data dir is empty")
	}
	if cfg.WebDir == "" {
		return errors.New("web dir is empty")
	}
	return nil
}
