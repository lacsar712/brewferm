package interlock

import (
	"fmt"

	"github.com/lacsar712/brewferm/internal/model"
)

func CheckTankPressure(psi, limit float64) error {
	if psi <= limit {
		return nil
	}
	return fmt.Errorf("pressure guard: %w", model.ErrTankPressure)
}
