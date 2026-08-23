package clock

import (
	"time"

	"github.com/lacsar712/brewferm/internal/model"
)

type MashWindow struct {
	clk      Clock
	duration time.Duration
}

func NewMashWindow(clk Clock, duration time.Duration) *MashWindow {
	if duration <= 0 {
		duration = 5 * time.Minute
	}
	return &MashWindow{clk: clk, duration: duration}
}

func (w *MashWindow) Active(anchor time.Time) bool {
	return WindowElapsed(w.clk, anchor, w.duration)
}

func (w *MashWindow) Require(anchor time.Time) error {
	if w.Active(anchor) {
		return nil
	}
	return model.ErrCoolantHold
}
