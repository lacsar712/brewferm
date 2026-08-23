package config

import "testing"

func TestDefaultValid(t *testing.T) {
	cfg := Default()
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestLoad(t *testing.T) {
	t.Setenv("BREWFERM_TANK", "FV-99")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.TankID != "FV-99" {
		t.Fatalf("tank %s", cfg.TankID)
	}
}