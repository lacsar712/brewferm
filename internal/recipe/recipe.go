package recipe

import (
	"time"

	"github.com/lacsar712/brewferm/internal/model"
)

type Recipe struct {
	ID          model.RecipeID
	Name        string
	Style       string
	Stages      []Stage
	TotalDays   int
	Description string
}

func (r Recipe) Validate() error {
	if r.ID == "" || len(r.Stages) == 0 {
		return model.Wrap("recipe", "empty", model.ErrRecipeInvalid)
	}
	for _, s := range r.Stages {
		if err := s.Validate(); err != nil {
			return err
		}
	}
	return nil
}

func (r Recipe) Duration() time.Duration {
	var d time.Duration
	for _, s := range r.Stages {
		d += s.Duration
	}
	return d
}

func (r Recipe) StageAt(offset time.Duration) (Stage, bool) {
	var acc time.Duration
	for _, s := range r.Stages {
		if offset < acc+s.Duration {
			return s, true
		}
		acc += s.Duration
	}
	return Stage{}, false
}

func (r Recipe) Clone() Recipe {
	out := r
	if len(r.Stages) > 0 {
		out.Stages = make([]Stage, len(r.Stages))
		copy(out.Stages, r.Stages)
	}
	return out
}