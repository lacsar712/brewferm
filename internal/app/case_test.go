package app

import (
	"context"
	"errors"
	"testing"

	"github.com/lacsar712/brewferm/internal/config"
	"github.com/lacsar712/brewferm/internal/model"
)

func TestCase(t *testing.T) {
	a, err := New(config.Default())
	if err != nil {
		t.Fatal(err)
	}
	err = a.HandleTankPressure(context.Background(), model.TankID(a.cfg.TankID), 25.0)
	if err == nil {
		t.Fatal("expected tank pressure error")
	}
	if !errors.Is(err, model.ErrTankPressure) {
		t.Fatalf("expected ErrTankPressure, got %v", err)
	}
}
