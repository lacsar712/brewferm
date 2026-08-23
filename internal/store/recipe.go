package store

import (
	"github.com/lacsar712/brewferm/internal/model"
	"github.com/lacsar712/brewferm/internal/recipe"
)

type RecipeStepSnapshot struct {
	Stage model.StageID
	TargetC float64
}

type RecipeSnapshot struct {
	ID    model.RecipeID
	Steps []RecipeStepSnapshot
}

func CloneRecipeSnapshot(s RecipeSnapshot) RecipeSnapshot {
	out := RecipeSnapshot{ID: s.ID}
	if len(s.Steps) > 0 {
		out.Steps = make([]RecipeStepSnapshot, len(s.Steps))
		copy(out.Steps, s.Steps)
	}
	return out
}

func SnapshotFromRecipe(r recipe.Recipe) RecipeSnapshot {
	out := RecipeSnapshot{ID: r.ID}
	for _, st := range r.Stages {
		out.Steps = append(out.Steps, RecipeStepSnapshot{Stage: st.ID, TargetC: st.TargetC})
	}
	return out
}
