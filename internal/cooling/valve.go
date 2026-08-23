package cooling

import (
	"context"
	"time"

	"github.com/lacsar712/brewferm/internal/interlock"
	"github.com/lacsar712/brewferm/internal/model"
)

type ValveActuator struct {
	lock *interlock.ValveLock
}

func NewValveActuator(lock *interlock.ValveLock) *ValveActuator {
	return &ValveActuator{lock: lock}
}

func (a *ValveActuator) Open(ctx context.Context, valve model.ValveID) error {
	return a.lock.WithLease(ctx, valve, 30*time.Second, func() error {
		return nil
	})
}

func (a *ValveActuator) Close(ctx context.Context, valve model.ValveID) error {
	return a.lock.WithLease(ctx, valve, 30*time.Second, func() error {
		return nil
	})
}

func (a *ValveActuator) Throttle(ctx context.Context, valve model.ValveID, pct float64) error {
	if pct < 0 || pct > 100 {
		return model.Wrap("valve", "throttle", model.ErrConflict)
	}
	return a.lock.WithLease(ctx, valve, 30*time.Second, func() error {
		return nil
	})
}