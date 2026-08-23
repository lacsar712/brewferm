package cooling

import (
	"context"
	"time"

	"github.com/lacsar712/brewferm/internal/clock"
)

type Ramp struct {
	FromC   float64
	ToC     float64
	RateCpm float64
	start   time.Time
	clk     clock.Clock
}

func NewRamp(clk clock.Clock, from, to, rate float64) *Ramp {
	return &Ramp{FromC: from, ToC: to, RateCpm: rate, start: clk.Now(), clk: clk}
}

func (r *Ramp) Current() float64 {
	elapsed := r.clk.Now().Sub(r.start).Minutes()
	delta := elapsed * r.RateCpm
	if r.ToC > r.FromC {
		cur := r.FromC + delta
		if cur > r.ToC {
			return r.ToC
		}
		return cur
	}
	cur := r.FromC - delta
	if cur < r.ToC {
		return r.ToC
	}
	return cur
}

func (r *Ramp) Done() bool {
	return r.Current() == r.ToC
}

func (r *Ramp) Wait(ctx context.Context) error {
	for !r.Done() {
		select {
		case <-ctx.Done():
			return context.Cause(ctx)
		default:
		}
		if pc, ok := r.clk.(*clock.ProcessClock); ok {
			pc.Step()
		} else {
			time.Sleep(10 * time.Millisecond)
		}
	}
	return nil
}