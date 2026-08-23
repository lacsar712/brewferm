package model

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound       = errors.New("not found")
	ErrConflict       = errors.New("conflict")
	ErrInvalidState   = errors.New("invalid state")
	ErrScheduleEmpty  = errors.New("schedule empty")
	ErrInterlock      = errors.New("interlock denied")
	ErrRecipeInvalid  = errors.New("recipe invalid")
	ErrCO2OutOfRange  = errors.New("co2 out of range")
	ErrTempOutOfRange = errors.New("temperature out of range")
	ErrTempOutOfBand  = errors.New("temperature out of band")
	ErrTankPressure   = errors.New("tank pressure exceeded")
	ErrCoolantHold    = errors.New("coolant hold not satisfied")
)

func Wrap(pkg, op string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s:%s: %w", pkg, op, err)
}
