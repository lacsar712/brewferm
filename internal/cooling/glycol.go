package cooling

import (
	"context"
	"time"

	"github.com/lacsar712/brewferm/internal/clock"
	"github.com/lacsar712/brewferm/internal/config"
	"github.com/lacsar712/brewferm/internal/ferment"
	"github.com/lacsar712/brewferm/internal/model"
	"github.com/lacsar712/brewferm/internal/store"
)

type GlycolPlant struct {
	cfg         config.Config
	clk         clock.Clock
	coordinator *PumpCoordinator
	zones       *ferment.ZoneTable
	flow        map[model.ZoneID]*FlowController
	hold        *ferment.HoldController
	sensors     *ferment.SensorBank
	store       *store.Memory
}

func NewGlycolPlant(cfg config.Config, clk clock.Clock, mem *store.Memory, zones *ferment.ZoneTable) *GlycolPlant {
	return &GlycolPlant{
		cfg: cfg, clk: clk, coordinator: NewPumpCoordinator(cfg, clk),
		zones: zones, flow: make(map[model.ZoneID]*FlowController),
		hold: ferment.NewHoldController(clk), sensors: ferment.NewSensorBank(clk), store: mem,
	}
}

func (p *GlycolPlant) PrimeZone(ctx context.Context, id model.ZoneID) error {
	deadline := p.clk.Now().Add(time.Duration(p.cfg.ZonePrimeSec) * time.Second)
	for p.clk.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return model.Wrap("glycol", "prime", context.Cause(ctx))
		default:
		}
		if err := p.zones.Prime(id); err != nil {
			return err
		}
		for _, z := range p.zones.Zones() {
			if z.ID == id && z.Ready {
				return nil
			}
		}
		if pc, ok := p.clk.(*clock.ProcessClock); ok {
			pc.Step()
		} else {
			time.Sleep(5 * time.Millisecond)
		}
	}
	return model.Wrap("glycol", "prime_timeout", model.ErrConflict)
}

func (p *GlycolPlant) BindFlow(id model.ZoneID, sp model.GlycolSetpoint) {
	p.flow[id] = NewFlowController(sp)
}

func (p *GlycolPlant) ObserveFlow(id model.ZoneID, lpm float64) error {
	fc, ok := p.flow[id]
	if !ok {
		return model.Wrap("glycol", "flow_bind", model.ErrNotFound)
	}
	fc.Observe(lpm)
	return nil
}

func (p *GlycolPlant) ValidateFlows(ctx context.Context) error {
	for id, fc := range p.flow {
		if err := fc.Validate(ctx); err != nil {
			return model.Wrap("glycol", string(id), err)
		}
	}
	return nil
}

func (p *GlycolPlant) ArmHold(w ferment.Window) { p.hold.Arm(w) }
func (p *GlycolPlant) HoldActive() bool         { return p.hold.Active() }
func (p *GlycolPlant) Coordinator() *PumpCoordinator {
	return p.coordinator
}
func (p *GlycolPlant) Sensors() *ferment.SensorBank { return p.sensors }
