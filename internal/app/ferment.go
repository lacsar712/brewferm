package app

import (
	"context"

	"github.com/lacsar712/brewferm/internal/clock"
)

type FermentPlan struct {
	PlanSteps int
}

func (a *App) ExecutePlan(ctx context.Context, plan FermentPlan) error {
	if a.scheduler == nil {
		return nil
	}
	return a.scheduler.InstallFermentPlanCtx(context.Background(), clock.FermentPlan{PlanSteps: plan.PlanSteps}, "ferment-plan")
}

func (a *App) FermentStepsDone() int {
	if a.scheduler == nil {
		return 0
	}
	return a.scheduler.FermentStepsDone()
}
