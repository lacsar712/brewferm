package model

import "time"

type TankState string

const (
	TankIdle      TankState = "idle"
	TankFilling   TankState = "filling"
	TankFerment   TankState = "ferment"
	TankDiacetyl  TankState = "diacetyl"
	TankCrash     TankState = "crash"
	TankHold      TankState = "hold"
	TankFault     TankState = "fault"
	TankShutdown  TankState = "shutdown"
)

type PumpState string

const (
	PumpOff     PumpState = "off"
	PumpStaging PumpState = "staging"
	PumpRun     PumpState = "run"
	PumpCoast   PumpState = "coast"
	PumpTrip    PumpState = "trip"
)

type ValvePosition string

const (
	ValveClosed    ValvePosition = "closed"
	ValveOpen      ValvePosition = "open"
	ValveThrottled ValvePosition = "throttled"
)

type GlycolSetpoint struct {
	LitersPerMinute float64
	TolerancePct    float64
}

func (g GlycolSetpoint) Within(actual float64) bool {
	if g.LitersPerMinute <= 0 {
		return actual <= 0
	}
	lo := g.LitersPerMinute * (1 - g.TolerancePct/100)
	hi := g.LitersPerMinute * (1 + g.TolerancePct/100)
	return actual >= lo && actual <= hi
}

type TempReading struct {
	Sensor  SensorID
	Celsius float64
	At      time.Time
}

type CO2Reading struct {
	Sensor  SensorID
	PSI     float64
	At      time.Time
}

type ZoneAssignment struct {
	Zone     ZoneID
	Setpoint GlycolSetpoint
	Enabled  bool
	LastFlow float64
	TargetC  float64
}

type TankSnapshot struct {
	ID        TankID
	State     TankState
	Zones     []ZoneAssignment
	Pumps     []PumpID
	CO2PSI    float64
	UpdatedAt time.Time
}

type FermentScheduleEntry struct {
	ID          ScheduleID
	Zone        ZoneID
	Start       time.Time
	End         time.Time
	Setpoint    GlycolSetpoint
	HoldCelsius float64
	CO2Target   float64
	RecipeStage StageID
}

type FermentSchedule struct {
	ID      ScheduleID
	Entries []FermentScheduleEntry
	Version int64
}

func (s FermentSchedule) Clone() FermentSchedule {
	out := FermentSchedule{ID: s.ID, Version: s.Version}
	if len(s.Entries) == 0 {
		return out
	}
	out.Entries = make([]FermentScheduleEntry, len(s.Entries))
	copy(out.Entries, s.Entries)
	return out
}

type AlarmEvent struct {
	Code     AlarmCode
	Message  string
	Tank     TankID
	RaisedAt time.Time
	Severity int
}

type GlycolRoute struct {
	From     ZoneID
	To       ZoneID
	Valve    ValveID
	Priority int
}