package app

import (
	"context"
	"time"

	"github.com/lacsar712/brewferm/internal/clock"
	"github.com/lacsar712/brewferm/internal/model"
)

type CoolantRamp struct {
	clk   clock.Clock
	tick  time.Duration
	steps int
	cur   float64
}

func NewCoolantRamp(clk clock.Clock, tick time.Duration, steps int) *CoolantRamp {
	if steps <= 0 {
		steps = 40
	}
	return &CoolantRamp{clk: clk, tick: tick, steps: steps}
}

func (r *CoolantRamp) Current() float64 { return r.cur }

func (r *CoolantRamp) Ramp(ctx context.Context, target float64, apply func(float64)) error {
	step := target / float64(r.steps)
	if step <= 0 {
		step = 0.5
	}
	cur := 0.0
	for cur < target {
		select {
		case <-ctx.Done():
			r.cur = cur
			return model.Wrap("coolant", "ramp", context.Cause(ctx))
		default:
		}
		cur += step
		if cur > target {
			cur = target
		}
		r.cur = cur
		apply(cur)
		if pc, ok := r.clk.(*clock.ProcessClock); ok {
			pc.Step()
		}
		time.Sleep(2 * time.Millisecond)
	}
	return nil
}

func (a *App) RunCoolantRamp(ctx context.Context, target float64) error {
	return a.coolantRamp.Ramp(ctx, target, func(v float64) { _ = v })
}
