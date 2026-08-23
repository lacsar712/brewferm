package fsm

import (
	"context"
	"fmt"

	"github.com/lacsar712/brewferm/internal/model"
)

type FermentState string

const (
	FermentIdle   FermentState = "idle"
	FermentMash   FermentState = "mash"
	FermentHold   FermentState = "hold"
	FermentCrash  FermentState = "crash"
)

var ErrIllegalFermentTransition = fmt.Errorf("illegal ferment transition")

type FermentFSM struct {
	id    model.TankID
	state FermentState
	hooks *FermentHookChain
}

func NewFermentFSM(id model.TankID, effect func(context.Context, model.TankID, FermentState, FermentState) error) *FermentFSM {
	_ = effect
	return &FermentFSM{id: id, state: FermentIdle, hooks: NewFermentHookChain()}
}

func (f *FermentFSM) Hooks() *FermentHookChain { return f.hooks }

func (f *FermentFSM) State() FermentState { return f.state }

func (f *FermentFSM) Dispatch(ctx context.Context, event string) (FermentState, error) {
	next, ok := allowedFerment(f.state, event)
	if !ok {
		// Illegal transition: state is unchanged, so no after-hooks (which may
		// carry side-effects like coolant valve pulses) may run. Returning here
		// before any hook execution prevents spuriously actuating valves while
		// the tank status line still reads idle (e.g. during shift-change gaps
		// where no operator valve command was issued).
		_ = ctx
		return f.state, fmt.Errorf("%s from %s: %w", event, f.state, ErrIllegalFermentTransition)
	}
	from := f.state
	if f.hooks != nil {
		if err := f.hooks.RunBefore(ctx, from, next, event); err != nil {
			return f.state, err
		}
	}
	f.state = next
	if f.hooks != nil {
		if err := f.hooks.RunAfter(ctx, from, next, event); err != nil {
			return f.state, err
		}
	}
	return f.state, nil
}

func allowedFerment(from FermentState, event string) (FermentState, bool) {
	switch from {
	case FermentIdle:
		if event == "mash_start" {
			return FermentMash, true
		}
	case FermentMash:
		if event == "hold" {
			return FermentHold, true
		}
	case FermentHold:
		if event == "crash" {
			return FermentCrash, true
		}
	case FermentCrash:
		if event == "done" {
			return FermentIdle, true
		}
	}
	return from, false
}
