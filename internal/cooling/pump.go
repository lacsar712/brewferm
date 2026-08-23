package cooling

import (
	"context"
	"time"

	"github.com/lacsar712/brewferm/internal/clock"
	"github.com/lacsar712/brewferm/internal/config"
	"github.com/lacsar712/brewferm/internal/fsm"
	"github.com/lacsar712/brewferm/internal/model"
)

type PumpCoordinator struct {
	cfg   config.Config
	clk   clock.Clock
	pumps map[model.PumpID]*pumpUnit
}

type pumpUnit struct {
	id    model.PumpID
	fsm   *pumpFSM
	state model.PumpState
}

type pumpFSM struct{ state model.PumpState }

func newPumpFSM() *pumpFSM { return &pumpFSM{state: model.PumpOff} }

func (p *pumpFSM) apply(event string) error {
	next, ok := fsm.AllowedPump(p.state, event)
	if !ok {
		return model.Wrap("pump_fsm", event, model.ErrInvalidState)
	}
	p.state = next
	return nil
}

func NewPumpCoordinator(cfg config.Config, clk clock.Clock) *PumpCoordinator {
	return &PumpCoordinator{cfg: cfg, clk: clk, pumps: make(map[model.PumpID]*pumpUnit)}
}

func (c *PumpCoordinator) Register(id model.PumpID) {
	c.pumps[id] = &pumpUnit{id: id, fsm: newPumpFSM(), state: model.PumpOff}
}

func (c *PumpCoordinator) Start(ctx context.Context, id model.PumpID) error {
	u, ok := c.pumps[id]
	if !ok {
		return model.Wrap("pump", string(id), model.ErrNotFound)
	}
	if err := u.fsm.apply("start"); err != nil {
		return err
	}
	u.state = u.fsm.state
	deadline := c.clk.Now().Add(time.Duration(c.cfg.ZonePrimeSec) * time.Second)
	for c.clk.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return model.Wrap("pump", "start", context.Cause(ctx))
		default:
		}
		if err := u.fsm.apply("staged"); err == nil {
			u.state = u.fsm.state
			return nil
		}
		if pc, ok := c.clk.(*clock.ProcessClock); ok {
			pc.Step()
		} else {
			time.Sleep(5 * time.Millisecond)
		}
	}
	return model.Wrap("pump", "stage_timeout", model.ErrConflict)
}

func (c *PumpCoordinator) Stop(ctx context.Context, id model.PumpID) error {
	u, ok := c.pumps[id]
	if !ok {
		return model.Wrap("pump", string(id), model.ErrNotFound)
	}
	if err := u.fsm.apply("stop"); err != nil {
		return err
	}
	u.state = u.fsm.state
	return u.fsm.apply("coast_done")
}

func (c *PumpCoordinator) State(id model.PumpID) (model.PumpState, bool) {
	u, ok := c.pumps[id]
	if !ok {
		return "", false
	}
	return u.state, true
}