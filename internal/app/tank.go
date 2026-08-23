package app

import (
	"context"

	"github.com/lacsar712/brewferm/internal/model"
)

func (a *App) BeginTankScope(ctx context.Context, tank model.TankID) (context.Context, context.CancelFunc) {
	if tank == "" {
		tank = model.TankID(a.cfg.TankID)
	}
	a.tankMu.Lock()
	if cancel, ok := a.tankCancels[tank]; ok {
		cancel()
	}
	child, cancel := context.WithCancel(ctx)
	a.tankCancels[tank] = cancel
	a.tankMu.Unlock()
	release := func() {
		a.tankMu.Lock()
		delete(a.tankCancels, tank)
		a.tankMu.Unlock()
		cancel()
	}
	return child, release
}

func (a *App) RunTank(ctx context.Context, tank model.TankID, fn func(context.Context) error) error {
	tankCtx, release := a.BeginTankScope(ctx, tank)
	defer release()
	return fn(tankCtx)
}
