package app

import (
	"context"
	"errors"
	"time"

	"github.com/lacsar712/brewferm/internal/ferment"
	"github.com/lacsar712/brewferm/internal/model"
)

// orchestrateStage applies recipe stage transitions, thermal balancing, and hold windows.
func (a *App) orchestrateStage(ctx context.Context) error {
	stage, ok := a.executor.CurrentStage()
	if !ok {
		return nil
	}
	if ev, ready, err := a.planner.Poll(ctx); err != nil {
		return err
	} else if ready && ev != "" {
		if err := a.tankFSM.Apply(ctx, ev); err != nil {
			return err
		}
	}
	a.co2.SetTarget(stage.CO2PSI)
	a.co2.Observe(stage.CO2PSI)
	a.plant.Sensors().RecordTemp("probe-1", stage.TargetC)
	a.profile.Append(a.clk.Now(), stage.TargetC, stage.CO2PSI, stage.ID)
	a.syncZoneThermal(stage.TargetC)
	if a.balancer.NeedsBalance() {
		for zone, sp := range a.balancer.Adjustments() {
			a.plant.BindFlow(zone, sp)
		}
	}
	reading := model.TempReading{Sensor: "probe-1", Celsius: stage.TargetC, At: a.clk.Now()}
	if compliant, _, ok := a.holdSched.Evaluate(reading); ok && !compliant {
		a.alarms = append(a.alarms, model.AlarmEvent{
			Code: "HOLD_DRIFT", Message: "hold window temperature drift",
			Tank: model.TankID(a.cfg.TankID), RaisedAt: a.clk.Now(), Severity: 2,
		})
	}
	return nil
}

func (a *App) syncZoneThermal(targetC float64) {
	for _, z := range a.zones.Zones() {
		if !z.Enabled {
			continue
		}
		probe := model.SensorID("probe-" + string(z.ID[len(z.ID)-1:]))
		temp := targetC
		if r, ok := a.plant.Sensors().LatestTemp(probe); ok {
			temp = r.Celsius
		}
		a.balancer.Update(z.ID, model.TempReading{
			Sensor: probe, Celsius: temp, At: a.clk.Now(),
		}, targetC, a.cfg.DefaultFlowLPM)
		a.glycolRouter.RecordLoad(z.ID, a.cfg.DefaultFlowLPM)
	}
}

func (a *App) runSpargeProfile(ctx context.Context) error {
	profiles := ferment.BuiltinSpargeProfiles()
	profile, ok := profiles["lager-headspace"]
	if !ok {
		return model.Wrap("app", "sparge", model.ErrNotFound)
	}
	runner, err := ferment.NewSpargeRunner(a.clk, a.co2, profile)
	if err != nil {
		return err
	}
	return runner.Run(ctx)
}

func (a *App) armMashFermentHolds(targetC float64) {
	phases := ferment.MashFermentWindows(
		a.clk, targetC+2, targetC,
		time.Duration(a.cfg.ThermalHoldMinutes)*time.Minute/2,
		time.Duration(a.cfg.ThermalHoldMinutes)*time.Minute,
	)
	a.holdSched.Arm(phases)
}

func (a *App) routeAllZones(ctx context.Context) error {
	for _, z := range a.zones.Zones() {
		if !z.Enabled || !z.Ready {
			continue
		}
		if err := a.glycolRouter.DispatchBalanced(ctx, z.ID, a.valves); err != nil {
			if errors.Is(err, model.ErrNotFound) {
				continue
			}
			return err
		}
	}
	return nil
}

func (a *App) StageProgress() float64 { return a.planner.StageProgress() }

func (a *App) ThermalSpread() float64 { return a.balancer.Spread() }

func (a *App) HoldKind() ferment.HoldKind { return a.holdSched.ActiveKind() }

func (a *App) GlycolRoutes() []model.GlycolRoute { return a.glycolRouter.Routes() }
