package app

import (
	"context"
	"fmt"
	"time"

	"github.com/lacsar712/brewferm/internal/model"
)

var CalibrateProbe func(ctx context.Context) error

func (a *App) CalibrateLevel(ctx context.Context, tank model.TankID, holder string) error {
	if err := a.tankLeases.Require(tank, holder, 30*time.Second); err != nil {
		return err
	}
	if CalibrateProbe != nil {
		if err := CalibrateProbe(ctx); err != nil {
			a.tankLeases.ReleaseHolder(tank, holder)
			return fmt.Errorf("calibrate: %w", err)
		}
	}
	a.tankLeases.ReleaseHolder(tank, holder)
	return nil
}
