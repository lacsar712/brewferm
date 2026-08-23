package app

import (
	"context"
	"fmt"
	"testing"

	"github.com/lacsar712/brewferm/internal/config"
	"github.com/lacsar712/brewferm/internal/model"
)

func TestCase(t *testing.T) {
	a, err := New(config.Default())
	if err != nil {
		t.Fatal(err)
	}
	tank := model.TankID(a.cfg.TankID)
	CalibrateProbe = func(ctx context.Context) error {
		return fmt.Errorf("level probe fault")
	}
	if err := a.CalibrateLevel(context.Background(), tank, "operator-a"); err == nil {
		t.Fatal("expected calibration probe failure")
	}
	CalibrateProbe = nil
	if err := a.CalibrateLevel(context.Background(), tank, "operator-b"); err != nil {
		t.Fatalf("second calibration blocked by leaked tank lease: %v", err)
	}
}
