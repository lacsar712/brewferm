package fsm

import (
	"context"

	"github.com/lacsar712/brewferm/internal/model"
)

type CO2State string

const (
	CO2Idle     CO2State = "idle"
	CO2Sparge   CO2State = "sparge"
	CO2Hold     CO2State = "hold"
	CO2Vent     CO2State = "vent"
	CO2Disabled CO2State = "disabled"
)

type CO2FSM struct {
	state CO2State
}

func NewCO2FSM() *CO2FSM { return &CO2FSM{state: CO2Idle} }

func (f *CO2FSM) State() CO2State { return f.state }

func (f *CO2FSM) Apply(ctx context.Context, event string) error {
	switch f.state {
	case CO2Idle:
		switch event {
		case "sparge":
			f.state = CO2Sparge
			return nil
		case "disable":
			f.state = CO2Disabled
			return nil
		}
	case CO2Sparge:
		switch event {
		case "hold":
			f.state = CO2Hold
			return nil
		case "vent":
			f.state = CO2Vent
			return nil
		case "fault":
			f.state = CO2Disabled
			return nil
		}
	case CO2Hold:
		switch event {
		case "vent":
			f.state = CO2Vent
			return nil
		case "resume":
			f.state = CO2Sparge
			return nil
		}
	case CO2Vent:
		switch event {
		case "idle":
			f.state = CO2Idle
			return nil
		}
	case CO2Disabled:
		if event == "enable" {
			f.state = CO2Idle
			return nil
		}
	}
	return model.Wrap("co2_fsm", event, model.ErrInvalidState)
}