package recipe

import (
	"context"
	"time"

	"github.com/lacsar712/brewferm/internal/clock"
	"github.com/lacsar712/brewferm/internal/model"
)

// StageTransition links a recipe stage boundary to a tank FSM event.
type StageTransition struct {
	FromStage model.StageID
	ToStage   model.StageID
	TankEvent string
}

func DefaultStageTransitions() []StageTransition {
	return []StageTransition{
		{FromStage: "primary", ToStage: "diacetyl", TankEvent: "diacetyl"},
		{FromStage: "primary", ToStage: "crash", TankEvent: "crash"},
		{FromStage: "diacetyl", ToStage: "crash", TankEvent: "crash"},
		{FromStage: "diacetyl", ToStage: "hold", TankEvent: "hold"},
		{FromStage: "hold", ToStage: "crash", TankEvent: "crash"},
		{FromStage: "crash", ToStage: "hold", TankEvent: "hold"},
	}
}

// TransitionPlanner watches recipe elapsed time and emits tank events at stage boundaries.
type TransitionPlanner struct {
	clk    clock.Clock
	recipe Recipe
	start  time.Time
	rules  map[model.StageID]string
	last   model.StageID
}

func NewTransitionPlanner(clk clock.Clock, r Recipe, rules []StageTransition) (*TransitionPlanner, error) {
	if err := r.Validate(); err != nil {
		return nil, err
	}
	m := make(map[model.StageID]string, len(rules))
	for _, rule := range rules {
		m[rule.FromStage] = rule.TankEvent
	}
	return &TransitionPlanner{
		clk: clk, recipe: r.Clone(), start: clk.Now(), rules: m,
	}, nil
}

func (p *TransitionPlanner) CurrentStage() (Stage, bool) {
	return p.recipe.StageAt(p.clk.Now().Sub(p.start))
}

func (p *TransitionPlanner) Poll(ctx context.Context) (string, bool, error) {
	select {
	case <-ctx.Done():
		return "", false, context.Cause(ctx)
	default:
	}
	stage, ok := p.CurrentStage()
	if !ok {
		return "transfer", true, nil
	}
	if p.last == "" {
		p.last = stage.ID
		return "", false, nil
	}
	if stage.ID == p.last {
		return "", false, nil
	}
	ev, found := p.rules[p.last]
	if !found {
		ev = string(stage.ID)
	}
	p.last = stage.ID
	return ev, true, nil
}

func (p *TransitionPlanner) AdvanceTo(stageID model.StageID) (time.Duration, bool) {
	var acc time.Duration
	for _, s := range p.recipe.Stages {
		if s.ID == stageID {
			return acc, true
		}
		acc += s.Duration
	}
	return 0, false
}

func (p *TransitionPlanner) RemainingInStage() time.Duration {
	stage, ok := p.CurrentStage()
	if !ok {
		return 0
	}
	offset := p.clk.Now().Sub(p.start)
	var acc time.Duration
	for _, s := range p.recipe.Stages {
		if s.ID == stage.ID {
			elapsed := offset - acc
			if elapsed >= s.Duration {
				return 0
			}
			return s.Duration - elapsed
		}
		acc += s.Duration
	}
	return 0
}

func (p *TransitionPlanner) StageProgress() float64 {
	stage, ok := p.CurrentStage()
	if !ok {
		return 1.0
	}
	offset := p.clk.Now().Sub(p.start)
	var acc time.Duration
	for _, s := range p.recipe.Stages {
		if s.ID == stage.ID {
			elapsed := offset - acc
			if s.Duration <= 0 {
				return 1.0
			}
			pct := float64(elapsed) / float64(s.Duration)
			if pct > 1 {
				return 1.0
			}
			return pct
		}
		acc += s.Duration
	}
	return 0
}
