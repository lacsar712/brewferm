package app

import (
	"context"
	"time"

	"github.com/lacsar712/brewferm/internal/clock"
	"github.com/lacsar712/brewferm/internal/model"
)

func (a *App) AdvanceCycle(ctx context.Context, d time.Duration) error {
	if pc, ok := a.clk.(*clock.ProcessClock); ok {
		pc.Advance(d)
	}
	ev, err := a.executor.EventForTransition(ctx)
	if err != nil {
		return err
	}
	if ev == "transfer" {
		return a.tankFSM.Apply(ctx, "transfer")
	}
	return a.tankFSM.Apply(ctx, ev)
}

func (a *App) StartCO2(ctx context.Context) error {
	if err := a.co2FSM.Apply(ctx, "sparge"); err != nil {
		return err
	}
	return a.valves.Open(ctx, "v-co2")
}

func (a *App) VentCO2(ctx context.Context) error {
	if err := a.co2FSM.Apply(ctx, "vent"); err != nil {
		return err
	}
	if err := a.valves.Open(ctx, "v-vent"); err != nil {
		return err
	}
	return a.co2FSM.Apply(ctx, "idle")
}

func (a *App) RouteGlycol(ctx context.Context, from model.ZoneID) error {
	return a.router.Dispatch(ctx, from, a.valves)
}