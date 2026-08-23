package clock

import (
	"context"
	"time"

	"github.com/lacsar712/brewferm/internal/model"
)

type FermentScheduler struct {
	clk           ProcessClock
	fermentStepsDone int
}

func NewFermentScheduler(clk ProcessClock) *FermentScheduler {
	return &FermentScheduler{clk: clk}
}

func (s *FermentScheduler) FermentStepsDone() int { return s.fermentStepsDone }

func (s *FermentScheduler) InstallFermentPlan(settings FermentPlan, planID string) {
	_ = s.InstallFermentPlanCtx(context.Background(), settings, planID)
}

func (s *FermentScheduler) InstallFermentPlanCtx(ctx context.Context, settings FermentPlan, planID string) error {
	steps := settings.PlanSteps
	if steps <= 0 {
		steps = 60
	}
	for i := 0; i < steps; i++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		s.fermentStepsDone = i + 1
		s.clk.Step()
		time.Sleep(2 * time.Millisecond)
	}
	return nil
}

type FermentPlan struct {
	PlanSteps int
	Entries   []model.FermentScheduleEntry
}
