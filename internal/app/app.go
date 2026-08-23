package app

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/lacsar712/brewferm/internal/clock"
	"github.com/lacsar712/brewferm/internal/config"
	"github.com/lacsar712/brewferm/internal/cooling"
	"github.com/lacsar712/brewferm/internal/ferment"
	"github.com/lacsar712/brewferm/internal/fsm"
	"github.com/lacsar712/brewferm/internal/interlock"
	"github.com/lacsar712/brewferm/internal/model"
	"github.com/lacsar712/brewferm/internal/recipe"
	"github.com/lacsar712/brewferm/internal/store"
)

type App struct {
	cfg       config.Config
	clk       clock.Clock
	mem       *store.Memory
	sched     *store.ScheduleStore
	plant     *cooling.GlycolPlant
	tankFSM   *fsm.TankFSM
	co2FSM    *fsm.CO2FSM
	zones     *ferment.ZoneTable
	co2       *ferment.CO2Controller
	profile   *ferment.Profile
	executor  *recipe.Executor
	planner   *recipe.TransitionPlanner
	guard     *interlock.Guard
	lock      *interlock.ValveLock
	valves    *cooling.ValveActuator
	router    *cooling.RouteTable
	glycolRouter *cooling.GlycolRouter
	balancer  *ferment.ThermalBalancer
	holdSched *ferment.MashHoldScheduler
	alarms       []model.AlarmEvent
	fermentFSM   *fsm.FermentFSM
	scheduler    *clock.FermentScheduler
	mashWindow   *clock.MashWindow
	tankLeases   *interlock.TankLeaseRegistry
	tankMu       sync.Mutex
	tankCancels  map[model.TankID]context.CancelFunc
	coolantRamp  *CoolantRamp
}

func New(cfg config.Config) (*App, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	start := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	clk := clock.NewProcessClock(start, cfg.ProcessTick())
	mem := store.NewMemory()
	tankID, err := model.ParseTankID(cfg.TankID)
	if err != nil {
		return nil, err
	}
	zones, err := ferment.NewZoneTable(tankID, cfg.ZoneCount)
	if err != nil {
		return nil, err
	}
	plant := cooling.NewGlycolPlant(cfg, clk, mem, zones)
	rec, ok := recipe.Get(model.RecipeID(cfg.DefaultRecipe))
	if !ok {
		return nil, model.Wrap("app", "recipe", model.ErrNotFound)
	}
	exec, err := recipe.NewExecutor(clk, rec)
	if err != nil {
		return nil, err
	}
	planner, err := recipe.NewTransitionPlanner(clk, rec, recipe.DefaultStageTransitions())
	if err != nil {
		return nil, err
	}
	routes := cooling.DefaultGlycolRoutes(cfg.ZoneCount)
	a := &App{
		cfg: cfg, clk: clk, mem: mem, sched: store.NewScheduleStore(mem),
		plant: plant, zones: zones, co2: ferment.NewCO2Controller(cfg.CO2MinPSI, cfg.CO2MaxPSI),
		profile: ferment.NewProfile(tankID), executor: exec, planner: planner,
		lock: interlock.NewValveLock(clk.Now),
		router: cooling.NewRouteTable(routes),
		glycolRouter: cooling.NewGlycolRouter(routes),
		balancer: ferment.NewThermalBalancer(cfg.DefaultFlowLPM, cfg.FlowTolerancePct, 1.5),
		holdSched:    ferment.NewMashHoldScheduler(clk),
		tankCancels:  make(map[model.TankID]context.CancelFunc),
	}
	a.valves = cooling.NewValveActuator(a.lock)
	a.guard = interlock.NewGuard(
		interlock.NoFaultState(func() model.TankState { return a.tankFSM.State() }),
		interlock.CO2InRange(func() float64 { return a.co2.Actual() }, cfg.CO2MinPSI, cfg.CO2MaxPSI),
	)
	a.tankFSM = fsm.NewTankFSM(tankID, a.onTankTransition)
	a.co2FSM = fsm.NewCO2FSM()
	a.plant.Coordinator().Register(model.PumpID("pump-1"))
	a.armMashFermentHolds(a.cfg.FermentTargetC)
	a.fermentFSM = fsm.NewFermentFSM(tankID, a.onFermentTransition)
	fsm.RegisterFermentValveHook(a.fermentFSM.Hooks())
	if pc, ok := a.clk.(*clock.ProcessClock); ok {
		a.scheduler = clock.NewFermentScheduler(*pc)
		a.mashWindow = clock.NewMashWindow(a.clk, time.Duration(cfg.MashWindowMinutes)*time.Minute)
	}
	a.tankLeases = interlock.NewTankLeaseRegistry(a.clk.Now)
	a.coolantRamp = NewCoolantRamp(a.clk, cfg.ProcessTick(), cfg.CoolantRampSteps)
	a.persistSnapshot(tankID)
	return a, nil
}

func (a *App) onTankTransition(ctx context.Context, tank model.TankID, from, to model.TankState) error {
	if to == model.TankFault {
		a.alarms = append(a.alarms, model.AlarmEvent{
			Code: "TANK_FAULT", Message: "tank fault transition", Tank: tank,
			RaisedAt: a.clk.Now(), Severity: 3,
		})
	}
	return nil
}

func (a *App) onFermentTransition(ctx context.Context, tank model.TankID, from, to fsm.FermentState) error {
	_ = ctx
	_ = tank
	_ = from
	_ = to
	return nil
}

func (a *App) persistSnapshot(id model.TankID) {
	b := store.NewSnapshotBuilder(id).State(a.tankFSM.State()).CO2(a.co2.Actual())
	for _, z := range a.zones.Zones() {
		b.Zone(model.ZoneAssignment{
			Zone: z.ID, Enabled: z.Enabled,
			Setpoint: model.GlycolSetpoint{LitersPerMinute: a.cfg.DefaultFlowLPM, TolerancePct: a.cfg.FlowTolerancePct},
			TargetC: a.cfg.FermentTargetC,
		})
	}
	a.mem.PutTank(b.Build(a.clk.Now()))
}

func (a *App) ApplyScheduleSnapshot(ctx context.Context, id model.ScheduleID) error {
	snap, err := a.sched.SnapshotClone(id)
	if err != nil {
		return err
	}
	now := a.clk.Now()
	entry, ok := a.sched.ActiveEntry(snap, now)
	if !ok {
		return model.Wrap("app", "schedule", model.ErrScheduleEmpty)
	}
	a.plant.BindFlow(entry.Zone, entry.Setpoint)
	a.plant.ArmHold(ferment.NewWindow(now, time.Duration(a.cfg.ThermalHoldMinutes)*time.Minute, entry.HoldCelsius))
	if err := a.co2.SetTarget(entry.CO2Target); err != nil {
		return err
	}
	return nil
}

func (a *App) RunOnce(ctx context.Context) error {
	if err := a.tankFSM.Apply(ctx, "fill"); err != nil {
		return err
	}
	zone := model.ZoneID("zone-1")
	if err := a.plant.PrimeZone(ctx, zone); err != nil {
		return err
	}
	if err := a.tankFSM.Apply(ctx, "pitch"); err != nil {
		return err
	}
	a.plant.BindFlow(zone, model.GlycolSetpoint{LitersPerMinute: a.cfg.DefaultFlowLPM, TolerancePct: a.cfg.FlowTolerancePct})
	if err := a.plant.Coordinator().Start(ctx, model.PumpID("pump-1")); err != nil {
		return err
	}
	a.plant.ObserveFlow(zone, a.cfg.DefaultFlowLPM)
	if err := a.plant.ValidateFlows(ctx); err != nil {
		return err
	}
	if err := a.orchestrateStage(ctx); err != nil {
		return err
	}
	if err := a.routeAllZones(ctx); err != nil {
		return err
	}
	stage, _ := a.executor.CurrentStage()
	a.plant.ArmHold(ferment.NewWindow(a.clk.Now(), time.Duration(a.cfg.ThermalHoldMinutes)*time.Minute, stage.TargetC))
	if err := a.tankFSM.Apply(ctx, "diacetyl"); err != nil {
		return err
	}
	if err := a.tankFSM.Apply(ctx, "crash"); err != nil {
		return err
	}
	if pc, ok := a.clk.(*clock.ProcessClock); ok {
		pc.Advance(time.Duration(a.cfg.ThermalHoldMinutes)*time.Minute + time.Second)
	}
	if err := a.tankFSM.Apply(ctx, "hold"); err != nil {
		return err
	}
	if err := a.guard.Check(ctx, model.TankID(a.cfg.TankID)); err != nil {
		return err
	}
	a.persistSnapshot(model.TankID(a.cfg.TankID))
	return nil
}

func (a *App) StatusLine() string {
	stage, _ := a.executor.CurrentStage()
	return fmt.Sprintf("tank=%s state=%s hold=%v zones=%d co2=%.1f stage=%s",
		a.cfg.TankID, a.tankFSM.State(), a.plant.HoldActive(), a.zones.EnabledCount(),
		a.co2.Actual(), stage.ID)
}

func (a *App) TankID() string { return a.cfg.TankID }

func (a *App) Snapshot() model.TankSnapshot {
	snap, _ := a.mem.GetTank(model.TankID(a.cfg.TankID))
	return snap
}

func (a *App) Telemetry() map[string]interface{} {
	stage, _ := a.executor.CurrentStage()
	return map[string]interface{}{
		"tank": a.cfg.TankID, "state": a.tankFSM.State(), "co2_psi": a.co2.Actual(),
		"hold_active": a.plant.HoldActive(), "stage": stage.ID, "target_c": stage.TargetC,
		"temps": a.plant.Sensors().AllTemps(), "thermal_spread": a.ThermalSpread(),
		"stage_progress": a.StageProgress(), "hold_kind": string(a.HoldKind()),
	}
}

func (a *App) Alarms() []model.AlarmEvent { return a.alarms }

func (a *App) ListenAddr() string { return a.cfg.ListenAddr }