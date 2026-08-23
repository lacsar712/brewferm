package fsm

import (
	"context"
	"testing"

	"github.com/lacsar712/brewferm/internal/model"
)

func TestCase(t *testing.T) {
	var pulses int
	FermentValvePulse = func() { pulses++ }
	f := NewFermentFSM(model.TankID("FV-01"), nil)
	RegisterFermentValveHook(f.Hooks())
	_, err := f.Dispatch(context.Background(), "hold")
	if err == nil {
		t.Fatal("expected illegal ferment transition error")
	}
	if pulses != 0 {
		t.Fatalf("illegal ferment transition should not pulse valve drive, got %d", pulses)
	}
}
