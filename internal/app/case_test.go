package app

import (
	"context"
	"testing"

	"github.com/lacsar712/brewferm/internal/config"
)

func TestCase(t *testing.T) {
	a, err := New(config.Default())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := a.RunCoolantRamp(ctx, float64(config.Default().CoolantRampSteps)); err == nil {
		t.Fatal("expected cancel during coolant ramp")
	}
}
