package recipe

import (
	"context"
	"time"

	"github.com/lacsar712/brewferm/internal/clock"
	"github.com/lacsar712/brewferm/internal/model"
)

type Executor struct {
	clk    clock.Clock
	recipe Recipe
	start  time.Time
}

func NewExecutor(clk clock.Clock, recipe Recipe) (*Executor, error) {
	if err := recipe.Validate(); err != nil {
		return nil, err
	}
	return &Executor{clk: clk, recipe: recipe.Clone(), start: clk.Now()}, nil
}

func (e *Executor) CurrentStage() (Stage, bool) {
	offset := e.clk.Now().Sub(e.start)
	return e.recipe.StageAt(offset)
}

func (e *Executor) Elapsed() time.Duration { return e.clk.Now().Sub(e.start) }

func (e *Executor) Remaining() time.Duration {
	total := e.recipe.Duration()
	elapsed := e.Elapsed()
	if elapsed >= total {
		return 0
	}
	return total - elapsed
}

func (e *Executor) EventForTransition(ctx context.Context) (string, error) {
	stage, ok := e.CurrentStage()
	if !ok {
		return "transfer", nil
	}
	select {
	case <-ctx.Done():
		return "", context.Cause(ctx)
	default:
	}
	switch stage.ID {
	case "primary":
		return "pitch", nil
	case "diacetyl":
		return "diacetyl", nil
	case "crash":
		return "crash", nil
	case "hold":
		return "hold", nil
	default:
		return "", model.Wrap("executor", string(stage.ID), model.ErrRecipeInvalid)
	}
}