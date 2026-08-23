package app

import (
	"context"
	"fmt"
	"time"

	"github.com/lacsar712/brewferm/internal/model"
)

func (a *App) ConfirmCoolantHold(ctx context.Context, anchor time.Time) error {
	if a.mashWindow == nil {
		return model.Wrap("app", "window", model.ErrCoolantHold)
	}
	if err := a.mashWindow.Require(anchor); err != nil {
		return fmt.Errorf("coolant hold: %w", err)
	}
	_ = ctx
	return nil
}
