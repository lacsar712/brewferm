package app

import (
	"context"
	"fmt"

	"github.com/lacsar712/brewferm/internal/interlock"
	"github.com/lacsar712/brewferm/internal/model"
)

func (a *App) HandleTankPressure(ctx context.Context, tank model.TankID, psi float64) error {
	_ = ctx
	if psi <= a.cfg.CO2MaxPSI {
		return nil
	}
	// Preserve the interlock's tank-pressure sentinel (relief-class) through the
	// alarm promotion so downstream can distinguish a pressure-over-limit event
	// from a generic interlock denial and route to the depressurization-reset branch.
	err := interlock.CheckTankPressure(psi, a.cfg.CO2MaxPSI)
	return fmt.Errorf("tank pressure: zone %s exceeded at %.1f psi: %w", tank, psi, err)
}
