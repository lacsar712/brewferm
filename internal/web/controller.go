package web

import (
	"github.com/lacsar712/brewferm/internal/model"
)

// Controller exposes tank state to the HMI API without importing app.
type Controller interface {
	TankID() string
	Snapshot() model.TankSnapshot
	Telemetry() map[string]interface{}
	Alarms() []model.AlarmEvent
	CheckTempBand(celsius float64) error
}
