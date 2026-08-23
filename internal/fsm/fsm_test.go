package fsm

import (
	"context"
	"testing"

	"github.com/lacsar712/brewferm/internal/model"
)

func TestTankFSMHappyPath(t *testing.T) {
	fsm := NewTankFSM("FV-01", nil)
	ctx := context.Background()
	for _, ev := range []string{"fill", "pitch", "diacetyl", "crash", "hold"} {
		if err := fsm.Apply(ctx, ev); err != nil {
			t.Fatalf("event %s: %v", ev, err)
		}
	}
	if fsm.State() != model.TankHold {
		t.Fatalf("state %s", fsm.State())
	}
}

func TestTankFSMIllegal(t *testing.T) {
	fsm := NewTankFSM("FV-01", nil)
	if err := fsm.Apply(context.Background(), "crash"); err == nil {
		t.Fatal("expected error")
	}
}

func TestCO2FSM(t *testing.T) {
	c := NewCO2FSM()
	ctx := context.Background()
	if err := c.Apply(ctx, "sparge"); err != nil {
		t.Fatal(err)
	}
	if err := c.Apply(ctx, "hold"); err != nil {
		t.Fatal(err)
	}
	if c.State() != CO2Hold {
		t.Fatal(c.State())
	}
}