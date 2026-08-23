package recipe

import (
	"time"

	"github.com/lacsar712/brewferm/internal/model"
)

var catalog map[model.RecipeID]Recipe

func init() {
	catalog = make(map[model.RecipeID]Recipe)
	registerBuiltinRecipes()
}

func registerBuiltinRecipes() {
	catalog["lager-standard"] = Recipe{
		ID: "lager-standard", Name: "Standard Lager", Style: "lager", TotalDays: 14,
		Description: "Primary ferment at 12C, diacetyl rest, crash cool to 2C",
		Stages: []Stage{
			{ID: "primary", Name: "Primary Ferment", TargetC: 12.0, CO2PSI: 12.0, Duration: 7 * 24 * time.Hour, RampRateCpm: 0.5},
			{ID: "diacetyl", Name: "Diacetyl Rest", TargetC: 14.0, CO2PSI: 12.0, Duration: 2 * 24 * time.Hour, RampRateCpm: 1.0},
			{ID: "crash", Name: "Crash Cool", TargetC: 2.0, CO2PSI: 10.0, Duration: 3 * 24 * time.Hour, RampRateCpm: 2.0},
		},
	}
	catalog["ale-fast"] = Recipe{
		ID: "ale-fast", Name: "Fast Ale", Style: "ale", TotalDays: 7,
		Stages: []Stage{
			{ID: "primary", Name: "Primary", TargetC: 18.0, CO2PSI: 10.0, Duration: 5 * 24 * time.Hour, RampRateCpm: 1.0},
			{ID: "crash", Name: "Crash", TargetC: 4.0, CO2PSI: 8.0, Duration: 2 * 24 * time.Hour, RampRateCpm: 3.0},
		},
	}
	catalog["wheat-summer"] = Recipe{
		ID: "wheat-summer", Name: "Summer Wheat", Style: "wheat", TotalDays: 10,
		Stages: []Stage{
			{ID: "primary", Name: "Primary", TargetC: 16.0, CO2PSI: 11.0, Duration: 6 * 24 * time.Hour, RampRateCpm: 0.8},
			{ID: "hold", Name: "Flavor Hold", TargetC: 16.0, CO2PSI: 11.0, Duration: 2 * 24 * time.Hour, RampRateCpm: 0},
			{ID: "crash", Name: "Crash", TargetC: 3.0, CO2PSI: 9.0, Duration: 2 * 24 * time.Hour, RampRateCpm: 2.5},
		},
	}
}

func Get(id model.RecipeID) (Recipe, bool) {
	r, ok := catalog[id]
	return r.Clone(), ok
}

func List() []Recipe {
	out := make([]Recipe, 0, len(catalog))
	for _, r := range catalog {
		out = append(out, r.Clone())
	}
	return out
}

func Register(r Recipe) error {
	if err := r.Validate(); err != nil {
		return err
	}
	catalog[r.ID] = r.Clone()
	return nil
}