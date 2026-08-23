package app

import (
	"context"
	"testing"

	"github.com/lacsar712/brewferm/internal/config"
	"github.com/lacsar712/brewferm/internal/model"
)

func TestAppRunOnce(t *testing.T) {
	cfg := config.Default()
	app, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := app.RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	line := app.StatusLine()
	if line == "" {
		t.Fatal("empty status")
	}
}

func TestSnapshot(t *testing.T) {
	cfg := config.Default()
	app, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	_ = app.RunOnce(context.Background())
	snap := app.Snapshot()
	if snap.ID != model.TankID(cfg.TankID) {
		t.Fatalf("snap %s", snap.ID)
	}
}

func TestTelemetry(t *testing.T) {
	cfg := config.Default()
	app, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	tel := app.Telemetry()
	if tel["tank"] != cfg.TankID {
		t.Fatal("telemetry")
	}
}