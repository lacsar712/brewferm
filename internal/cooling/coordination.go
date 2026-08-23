package cooling

import (
	"context"

	"github.com/lacsar712/brewferm/internal/model"
)

type RouteTable struct {
	routes []model.GlycolRoute
}

func NewRouteTable(routes []model.GlycolRoute) *RouteTable {
	return &RouteTable{routes: routes}
}

func (rt *RouteTable) Best(from model.ZoneID) (model.GlycolRoute, bool) {
	var best model.GlycolRoute
	found := false
	for _, r := range rt.routes {
		if r.From != from {
			continue
		}
		if !found || r.Priority > best.Priority {
			best = r
			found = true
		}
	}
	return best, found
}

func (rt *RouteTable) Dispatch(ctx context.Context, from model.ZoneID, valves *ValveActuator) error {
	route, ok := rt.Best(from)
	if !ok {
		return model.Wrap("route", string(from), model.ErrNotFound)
	}
	return valves.Open(ctx, route.Valve)
}