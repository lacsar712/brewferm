package cooling

import (
	"context"

	"github.com/lacsar712/brewferm/internal/model"
)

type FlowController struct {
	setpoint model.GlycolSetpoint
	actual   float64
}

func NewFlowController(sp model.GlycolSetpoint) *FlowController { return &FlowController{setpoint: sp} }
func (f *FlowController) SetSetpoint(sp model.GlycolSetpoint)  { f.setpoint = sp }
func (f *FlowController) Observe(lpm float64)                   { f.actual = lpm }
func (f *FlowController) Actual() float64                       { return f.actual }
func (f *FlowController) Setpoint() model.GlycolSetpoint        { return f.setpoint }

func (f *FlowController) Validate(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return model.Wrap("flow", "canceled", context.Cause(ctx))
	default:
	}
	if !f.setpoint.Within(f.actual) {
		return model.Wrap("flow", "setpoint", model.ErrConflict)
	}
	return nil
}