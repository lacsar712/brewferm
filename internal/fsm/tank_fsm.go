package fsm

import (
	"context"

	"github.com/lacsar712/brewferm/internal/model"
)

type TankSideEffect func(ctx context.Context, tank model.TankID, from, to model.TankState) error

type TankFSM struct {
	id       model.TankID
	state    model.TankState
	onChange TankSideEffect
}

func NewTankFSM(id model.TankID, effect TankSideEffect) *TankFSM {
	return &TankFSM{id: id, state: model.TankIdle, onChange: effect}
}

func (f *TankFSM) State() model.TankState { return f.state }

func (f *TankFSM) Apply(ctx context.Context, event string) error {
	next, err := MustTank(f.state, event)
	if err != nil {
		return err
	}
	prev := f.state
	if f.onChange != nil {
		if err := f.onChange(ctx, f.id, prev, next); err != nil {
			return model.Wrap("tank_fsm", "side_effect", err)
		}
	}
	f.state = next
	return nil
}

func (f *TankFSM) Reset() { f.state = model.TankIdle }