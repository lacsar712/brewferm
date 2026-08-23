package config

import "time"

type Config struct {
	TankID              string
	ZoneCount           int
	DefaultFlowLPM      float64
	FlowTolerancePct    float64
	ZonePrimeSec        int
	ThermalHoldMinutes  int
	ProcessTickMs       int
	AlarmBufferSize     int
	ListenAddr          string
	DefaultRecipe       string
	CO2MinPSI           float64
	CO2MaxPSI           float64
	FermentTargetC      float64
	CrashTargetC        float64
	CoolantRampSteps    int
	FermentPlanSteps    int
	MashWindowMinutes   int
}

func Default() Config {
	return Config{
		TankID: "FV-01", ZoneCount: 4, DefaultFlowLPM: 45, FlowTolerancePct: 8,
		ZonePrimeSec: 30, ThermalHoldMinutes: 5, ProcessTickMs: 100, AlarmBufferSize: 64,
		ListenAddr: ":8080", DefaultRecipe: "lager-standard",
		CO2MinPSI: 8, CO2MaxPSI: 18, FermentTargetC: 12.0, CrashTargetC: 2.0,
		CoolantRampSteps: 40, FermentPlanSteps: 60, MashWindowMinutes: 2,
	}
}

func (c Config) ProcessTick() time.Duration {
	if c.ProcessTickMs <= 0 {
		return 100 * time.Millisecond
	}
	return time.Duration(c.ProcessTickMs) * time.Millisecond
}

func (c Config) Validate() error {
	if c.TankID == "" {
		return errMissing("tank_id")
	}
	if c.ZoneCount < 1 {
		return errMissing("zone_count")
	}
	if c.DefaultFlowLPM <= 0 {
		return errMissing("default_flow_lpm")
	}
	return nil
}
