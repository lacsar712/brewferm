package cooling

import (
	"context"
	"sort"
	"strconv"
	"sync"

	"github.com/lacsar712/brewferm/internal/model"
)

// GlycolRouter manages multi-zone glycol routing with load-aware dispatch.
type GlycolRouter struct {
	mu        sync.Mutex
	routes    []model.GlycolRoute
	zoneLoads map[model.ZoneID]float64
}

func NewGlycolRouter(routes []model.GlycolRoute) *GlycolRouter {
	cp := make([]model.GlycolRoute, len(routes))
	copy(cp, routes)
	return &GlycolRouter{
		routes: cp, zoneLoads: make(map[model.ZoneID]float64),
	}
}

func (gr *GlycolRouter) Routes() []model.GlycolRoute {
	gr.mu.Lock()
	defer gr.mu.Unlock()
	out := make([]model.GlycolRoute, len(gr.routes))
	copy(out, gr.routes)
	return out
}

func (gr *GlycolRouter) Outbound(from model.ZoneID) []model.GlycolRoute {
	gr.mu.Lock()
	defer gr.mu.Unlock()
	var out []model.GlycolRoute
	for _, r := range gr.routes {
		if r.From == from {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Priority > out[j].Priority
	})
	return out
}

func (gr *GlycolRouter) RecordLoad(zone model.ZoneID, lpm float64) {
	gr.mu.Lock()
	defer gr.mu.Unlock()
	gr.zoneLoads[zone] = lpm
}

func (gr *GlycolRouter) Load(zone model.ZoneID) float64 {
	gr.mu.Lock()
	defer gr.mu.Unlock()
	return gr.zoneLoads[zone]
}

// Balance picks the least-loaded destination among routes from a zone.
func (gr *GlycolRouter) Balance(from model.ZoneID) (model.GlycolRoute, error) {
	routes := gr.Outbound(from)
	if len(routes) == 0 {
		return model.GlycolRoute{}, model.Wrap("glycol_router", string(from), model.ErrNotFound)
	}
	gr.mu.Lock()
	defer gr.mu.Unlock()
	best := routes[0]
	bestLoad := gr.zoneLoads[best.To]
	for _, r := range routes[1:] {
		load := gr.zoneLoads[r.To]
		if load < bestLoad || (load == bestLoad && r.Priority > best.Priority) {
			best = r
			bestLoad = load
		}
	}
	return best, nil
}

func (gr *GlycolRouter) DispatchBalanced(ctx context.Context, from model.ZoneID, valves *ValveActuator) error {
	route, err := gr.Balance(from)
	if err != nil {
		return err
	}
	return valves.Open(ctx, route.Valve)
}

func (gr *GlycolRouter) Table() *RouteTable {
	gr.mu.Lock()
	defer gr.mu.Unlock()
	return NewRouteTable(gr.routes)
}

func DefaultGlycolRoutes(zoneCount int) []model.GlycolRoute {
	if zoneCount < 2 {
		return nil
	}
	routes := make([]model.GlycolRoute, 0, zoneCount-1)
	for i := 1; i < zoneCount; i++ {
		from := model.ZoneID("zone-" + strconv.Itoa(i))
		to := model.ZoneID("zone-" + strconv.Itoa(i+1))
		routes = append(routes, model.GlycolRoute{
			From: from, To: to,
			Valve: model.ValveID("v-glycol-" + strconv.Itoa(i)),
			Priority: 10 - i,
		})
	}
	return routes
}
