package model

import (
	"fmt"
	"strings"
)

type TankID string
type ZoneID string
type SensorID string
type ValveID string
type PumpID string
type RecipeID string
type ScheduleID string
type AlarmCode string
type StageID string

func ParseTankID(s string) (TankID, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", fmt.Errorf("tank id empty")
	}
	return TankID(s), nil
}

func (t TankID) String() string { return string(t) }
func (z ZoneID) String() string { return string(z) }
func (s SensorID) String() string { return string(s) }
func (v ValveID) String() string { return string(v) }
func (p PumpID) String() string { return string(p) }
func (r RecipeID) String() string { return string(r) }
func (s ScheduleID) String() string { return string(s) }
func (a AlarmCode) String() string { return string(a) }
func (s StageID) String() string { return string(s) }