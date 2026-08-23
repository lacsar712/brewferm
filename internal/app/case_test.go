package app

import (
	"context"
	"testing"
	"time"

	"github.com/lacsar712/brewferm/internal/config"
)

func TestCase(t *testing.T) {
	cfg := config.Default()
	cfg.FermentPlanSteps = 80
	a, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = a.ExecutePlan(ctx, FermentPlan{PlanSteps: cfg.FermentPlanSteps})
	}()
	time.Sleep(5 * time.Millisecond)
	cancel()
	<-done
	if a.FermentStepsDone() >= cfg.FermentPlanSteps {
		t.Fatalf("ferment plan finished after cancel: %d steps", a.FermentStepsDone())
	}
}
