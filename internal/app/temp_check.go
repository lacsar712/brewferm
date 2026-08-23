package app

import (
	"fmt"

	"github.com/lacsar712/brewferm/internal/model"
)

func (a *App) CheckTempBand(celsius float64) error {
	limit := a.cfg.FermentTargetC + a.cfg.FlowTolerancePct
	if celsius <= limit {
		return nil
	}
	return fmt.Errorf("temp band: %w", model.ErrTempOutOfBand)
}
