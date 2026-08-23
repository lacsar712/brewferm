package ferment

import (
	"context"
	"time"

	"github.com/lacsar712/brewferm/internal/clock"
	"github.com/lacsar712/brewferm/internal/model"
)

// SpargeStep is one pressure segment in a CO2 sparge profile.
type SpargeStep struct {
	TargetPSI float64
	Duration  time.Duration
	VentAfter bool
}

// SpargeProfile sequences CO2 pressure ramps for headspace conditioning.
type SpargeProfile struct {
	Name  string
	Steps []SpargeStep
}

func (p SpargeProfile) Validate(minPSI, maxPSI float64) error {
	if len(p.Steps) == 0 {
		return model.Wrap("sparge", "empty", model.ErrRecipeInvalid)
	}
	for i, step := range p.Steps {
		if step.TargetPSI < minPSI || step.TargetPSI > maxPSI {
			return model.Wrap("sparge", "step", model.ErrCO2OutOfRange)
		}
		if step.Duration <= 0 {
			return model.Wrap("sparge", "duration", model.ErrRecipeInvalid)
		}
		_ = i
	}
	return nil
}

func (p SpargeProfile) TotalDuration() time.Duration {
	var d time.Duration
	for _, s := range p.Steps {
		d += s.Duration
	}
	return d
}

func BuiltinSpargeProfiles() map[string]SpargeProfile {
	return map[string]SpargeProfile{
		"lager-headspace": {
			Name: "lager-headspace",
			Steps: []SpargeStep{
				{TargetPSI: 10.0, Duration: 5 * time.Minute},
				{TargetPSI: 12.0, Duration: 15 * time.Minute},
				{TargetPSI: 12.0, Duration: 30 * time.Minute, VentAfter: true},
			},
		},
		"ale-soft": {
			Name: "ale-soft",
			Steps: []SpargeStep{
				{TargetPSI: 8.0, Duration: 10 * time.Minute},
				{TargetPSI: 10.0, Duration: 20 * time.Minute},
			},
		},
	}
}

// SpargeRunner executes a sparge profile against a CO2 controller.
type SpargeRunner struct {
	clk       clock.Clock
	co2       *CO2Controller
	profile   SpargeProfile
	stepIdx   int
	stepStart time.Time
	vented    bool
}

func NewSpargeRunner(clk clock.Clock, co2 *CO2Controller, profile SpargeProfile) (*SpargeRunner, error) {
	if err := profile.Validate(co2.minPSI, co2.maxPSI); err != nil {
		return nil, err
	}
	return &SpargeRunner{
		clk: clk, co2: co2, profile: profile, stepStart: clk.Now(),
	}, nil
}

func (r *SpargeRunner) CurrentStep() (SpargeStep, bool) {
	if r.stepIdx >= len(r.profile.Steps) {
		return SpargeStep{}, false
	}
	return r.profile.Steps[r.stepIdx], true
}

func (r *SpargeRunner) Tick(ctx context.Context) (done bool, vent bool, err error) {
	select {
	case <-ctx.Done():
		return false, false, context.Cause(ctx)
	default:
	}
	step, ok := r.CurrentStep()
	if !ok {
		return true, false, nil
	}
	if err := r.co2.SetTarget(step.TargetPSI); err != nil {
		return false, false, err
	}
	r.co2.Observe(step.TargetPSI)
	elapsed := r.clk.Now().Sub(r.stepStart)
	if elapsed < step.Duration {
		return false, false, nil
	}
	vent = step.VentAfter && !r.vented
	if vent {
		r.vented = true
	}
	r.stepIdx++
	r.stepStart = r.clk.Now()
	if r.stepIdx >= len(r.profile.Steps) {
		return true, vent, nil
	}
	return false, vent, nil
}

func (r *SpargeRunner) Run(ctx context.Context) error {
	for {
		done, _, err := r.Tick(ctx)
		if err != nil {
			return err
		}
		if done {
			return nil
		}
		if pc, ok := r.clk.(*clock.ProcessClock); ok {
			pc.Step()
		} else {
			time.Sleep(10 * time.Millisecond)
		}
	}
}

func (r *SpargeRunner) Progress() float64 {
	if len(r.profile.Steps) == 0 {
		return 1.0
	}
	total := r.profile.TotalDuration()
	if total <= 0 {
		return 1.0
	}
	var done time.Duration
	for i := 0; i < r.stepIdx; i++ {
		done += r.profile.Steps[i].Duration
	}
	if r.stepIdx < len(r.profile.Steps) {
		step := r.profile.Steps[r.stepIdx]
		elapsed := r.clk.Now().Sub(r.stepStart)
		if elapsed > step.Duration {
			elapsed = step.Duration
		}
		done += elapsed
	}
	pct := float64(done) / float64(total)
	if pct > 1 {
		return 1.0
	}
	return pct
}
