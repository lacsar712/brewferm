package recipe

import (
	"time"

	"github.com/lacsar712/brewferm/internal/model"
)

type Stage struct {
	ID          model.StageID
	Name        string
	TargetC     float64
	CO2PSI      float64
	Duration    time.Duration
	RampRateCpm float64
}

func (s Stage) Validate() error {
	if s.ID == "" {
		return model.Wrap("stage", "id", model.ErrRecipeInvalid)
	}
	if s.Duration <= 0 {
		return model.Wrap("stage", "duration", model.ErrRecipeInvalid)
	}
	return nil
}