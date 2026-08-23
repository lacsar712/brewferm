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
	// Release the tank lease on every return path, including the probe-failure
	// route. A missed release here leaves the tank "busy" to other holders
	// (e.g. the morning batch) until a full process restart, since the process
	// clock does not advance on its own to age out the TTL.
	defer a.tankLeases.ReleaseHolder(tank, holder)
	if CalibrateProbe != nil {
		if err := CalibrateProbe(ctx); err != nil {
			return fmt.Errorf("calibrate: %w", err)
		}
	}
	return nil
}
