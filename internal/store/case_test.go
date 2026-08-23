package store

import (
	"testing"

	"github.com/lacsar712/brewferm/internal/model"
)

func TestCase(t *testing.T) {
	orig := RecipeSnapshot{
		ID: model.RecipeID("lager-standard"),
		Steps: []RecipeStepSnapshot{
			{Stage: model.StageID("pitch"), TargetC: 12.0},
		},
	}
	clone := CloneRecipeSnapshot(orig)
	clone.Steps[0].TargetC = 99.0
	if orig.Steps[0].TargetC == 99.0 {
		t.Fatal("clone mutated original recipe Steps backing array")
	}
}
