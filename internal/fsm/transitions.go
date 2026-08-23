package fsm

import (
	"fmt"

	"github.com/lacsar712/brewferm/internal/model"
)

type Transition struct {
	From  model.TankState
	To    model.TankState
	Event string
}

var tankTransitions = []Transition{
	{model.TankIdle, model.TankFilling, "fill"},
	{model.TankFilling, model.TankFerment, "pitch"},
	{model.TankFerment, model.TankDiacetyl, "diacetyl"},
	{model.TankDiacetyl, model.TankCrash, "crash"},
	{model.TankCrash, model.TankHold, "hold"},
	{model.TankHold, model.TankFerment, "resume"},
	{model.TankFerment, model.TankIdle, "transfer"},
	{model.TankFilling, model.TankFault, "fault"},
	{model.TankFerment, model.TankFault, "fault"},
	{model.TankDiacetyl, model.TankFault, "fault"},
	{model.TankCrash, model.TankFault, "fault"},
	{model.TankHold, model.TankFault, "fault"},
	{model.TankFault, model.TankShutdown, "shutdown"},
	{model.TankIdle, model.TankShutdown, "shutdown"},
}

func AllowedTank(from model.TankState, event string) (model.TankState, bool) {
	for _, t := range tankTransitions {
		if t.From == from && t.Event == event {
			return t.To, true
		}
	}
	return from, false
}

func MustTank(from model.TankState, event string) (model.TankState, error) {
	to, ok := AllowedTank(from, event)
	if !ok {
		return from, model.Wrap("tank_fsm", "illegal_transition", fmt.Errorf("%s -> %s", from, event))
	}
	return to, nil
}

var pumpTransitions = []struct {
	from, to model.PumpState
	event    string
}{
	{model.PumpOff, model.PumpStaging, "start"},
	{model.PumpStaging, model.PumpRun, "staged"},
	{model.PumpRun, model.PumpCoast, "stop"},
	{model.PumpCoast, model.PumpOff, "coast_done"},
	{model.PumpRun, model.PumpTrip, "trip"},
	{model.PumpStaging, model.PumpTrip, "trip"},
}

func AllowedPump(from model.PumpState, event string) (model.PumpState, bool) {
	for _, t := range pumpTransitions {
		if t.from == from && t.event == event {
			return t.to, true
		}
	}
	return from, false
}