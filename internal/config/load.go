package config

import (
	"os"
	"strconv"
)

type missingError string

func (e missingError) Error() string { return "config: missing " + string(e) }
func errMissing(field string) error { return missingError(field) }

func Load() (Config, error) {
	cfg := Default()
	if v := os.Getenv("BREWFERM_TANK"); v != "" {
		cfg.TankID = v
	}
	if v := os.Getenv("BREWFERM_LISTEN"); v != "" {
		cfg.ListenAddr = v
	}
	if v := os.Getenv("BREWFERM_RECIPE"); v != "" {
		cfg.DefaultRecipe = v
	}
	if v := os.Getenv("BREWFERM_ZONES"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cfg.ZoneCount = n
		}
	}
	return cfg, cfg.Validate()
}