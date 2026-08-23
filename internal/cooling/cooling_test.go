package cooling

import (
	"context"
	"testing"
	"time"

	"github.com/lacsar712/brewferm/internal/clock"
	"github.com/lacsar712/brewferm/internal/config"
	"github.com/lacsar712/brewferm/internal/ferment"
	"github.com/lacsar712/brewferm/internal/model"
	"github.com/lacsar712/brewferm/internal/store"
)

func TestFlowController(t *testing.T) {
	sp := model.GlycolSetpoint{LitersPerMinute: 50, TolerancePct: 10}
	fc := NewFlowController(sp)
	fc.Observe(48)
	if err := fc.Validate(context.Background()); err != nil {
		t.Fatal(err)
	}
	fc.Observe(10)
	if err := fc.Validate(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

func TestGlycolPlantPrime(t *testing.T) {
	cfg := config.Default()
	clk := clock.NewProcessClock(time.Now(), time.Millisecond)
	mem := store.NewMemory()
	zt, _ := ferment.NewZoneTable("FV-01", 2)
	plant := NewGlycolPlant(cfg, clk, mem, zt)
	ctx := context.Background()
	if err := plant.PrimeZone(ctx, "zone-1"); err != nil {
		t.Fatal(err)
	}
}

func TestRamp(t *testing.T) {
	clk := clock.NewProcessClock(time.Now(), 100*time.Millisecond)
	r := NewRamp(clk, 20, 10, 5)
	clk.Advance(3 * time.Minute)
	if !r.Done() {
		t.Fatalf("ramp not done, current=%.1f", r.Current())
	}
}

func TestPumpCoordinator(t *testing.T) {
	cfg := config.Default()
	clk := clock.NewProcessClock(time.Now(), time.Millisecond)
	coord := NewPumpCoordinator(cfg, clk)
	coord.Register("pump-1")
	if err := coord.Start(context.Background(), "pump-1"); err != nil {
		t.Fatal(err)
	}
	st, ok := coord.State("pump-1")
	if !ok || st != model.PumpRun {
		t.Fatalf("state %s ok=%v", st, ok)
	}
}