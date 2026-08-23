package ferment

import (
	"context"

	"github.com/lacsar712/brewferm/internal/model"
)

type CO2Controller struct {
	target float64
	minPSI float64
	maxPSI float64
	actual float64
}

func NewCO2Controller(minPSI, maxPSI float64) *CO2Controller {
	return &CO2Controller{minPSI: minPSI, maxPSI: maxPSI}
}

func (c *CO2Controller) SetTarget(psi float64) error {
	if psi < c.minPSI || psi > c.maxPSI {
		return model.Wrap("co2", "target", model.ErrCO2OutOfRange)
	}
	c.target = psi
	return nil
}

func (c *CO2Controller) Target() float64 { return c.target }

func (c *CO2Controller) Observe(psi float64) { c.actual = psi }

func (c *CO2Controller) Actual() float64 { return c.actual }

func (c *CO2Controller) WithinBand() bool {
	if c.target == 0 {
		return true
	}
	diff := c.actual - c.target
	if diff < 0 {
		diff = -diff
	}
	return diff <= 1.0
}

func (c *CO2Controller) Validate(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return model.Wrap("co2", "canceled", context.Cause(ctx))
	default:
	}
	if c.actual < c.minPSI || c.actual > c.maxPSI {
		return model.Wrap("co2", "range", model.ErrCO2OutOfRange)
	}
	return nil
}