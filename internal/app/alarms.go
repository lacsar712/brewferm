package app

import (
	"context"
	"fmt"

	"github.com/lacsar712/brewferm/internal/interlock"
	"github.com/lacsar712/brewferm/internal/model"
)

func (a *App) HandleTankPressure(ctx context.Context, tank model.TankID, psi float64) error {
	if psi <= a.cfg.CO2MaxPSI {
		return nil
	}
	_ = interlock.CheckTankPressure(psi, a.cfg.CO2MaxPSI)
	_ = ctx
	return fmt.Errorf("tank pressure: zone %s exceeded at %.1f psi", tank, psi)
}
