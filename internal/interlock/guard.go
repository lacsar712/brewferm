package interlock

import (
	"context"
	"sync"

	"github.com/lacsar712/brewferm/internal/model"
)

type Guard struct {
	mu      sync.RWMutex
	rules   []Rule
	violations []string
}

type Rule func(ctx context.Context, tank model.TankID) error

func NewGuard(rules ...Rule) *Guard {
	return &Guard{rules: rules}
}

func (g *Guard) Check(ctx context.Context, tank model.TankID) error {
	g.mu.RLock()
	defer g.mu.RUnlock()
	for _, rule := range g.rules {
		if err := rule(ctx, tank); err != nil {
			g.mu.RUnlock()
			g.mu.Lock()
			g.violations = append(g.violations, err.Error())
			g.mu.Unlock()
			g.mu.RLock()
			return err
		}
	}
	return nil
}

func (g *Guard) Violations() []string {
	g.mu.RLock()
	defer g.mu.RUnlock()
	out := make([]string, len(g.violations))
	copy(out, g.violations)
	return out
}

func NoFaultState(getState func() model.TankState) Rule {
	return func(ctx context.Context, tank model.TankID) error {
		if getState() == model.TankFault {
			return model.Wrap("guard", string(tank), model.ErrInterlock)
		}
		return nil
	}
}

func CO2InRange(getPSI func() float64, min, max float64) Rule {
	return func(ctx context.Context, tank model.TankID) error {
		psi := getPSI()
		if psi < min || psi > max {
			return model.Wrap("guard", "co2", model.ErrCO2OutOfRange)
		}
		return nil
	}
}