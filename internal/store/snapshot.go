package store

import (
	"time"

	"github.com/lacsar712/brewferm/internal/model"
)

type SnapshotBuilder struct {
	id    model.TankID
	state model.TankState
	zones []model.ZoneAssignment
	pumps []model.PumpID
	co2   float64
}

func NewSnapshotBuilder(id model.TankID) *SnapshotBuilder {
	return &SnapshotBuilder{id: id, state: model.TankIdle}
}

func (b *SnapshotBuilder) State(s model.TankState) *SnapshotBuilder {
	b.state = s
	return b
}

func (b *SnapshotBuilder) Zone(a model.ZoneAssignment) *SnapshotBuilder {
	b.zones = append(b.zones, a)
	return b
}

func (b *SnapshotBuilder) Pump(id model.PumpID) *SnapshotBuilder {
	b.pumps = append(b.pumps, id)
	return b
}

func (b *SnapshotBuilder) CO2(psi float64) *SnapshotBuilder {
	b.co2 = psi
	return b
}

func (b *SnapshotBuilder) Build(at time.Time) model.TankSnapshot {
	zones := make([]model.ZoneAssignment, len(b.zones))
	copy(zones, b.zones)
	pumps := make([]model.PumpID, len(b.pumps))
	copy(pumps, b.pumps)
	return model.TankSnapshot{ID: b.id, State: b.state, Zones: zones, Pumps: pumps, CO2PSI: b.co2, UpdatedAt: at}
}

func DiffZones(before, after model.TankSnapshot) []model.ZoneID {
	index := make(map[model.ZoneID]model.ZoneAssignment)
	for _, z := range before.Zones {
		index[z.Zone] = z
	}
	var changed []model.ZoneID
	for _, z := range after.Zones {
		prev, ok := index[z.Zone]
		if !ok || prev.LastFlow != z.LastFlow || prev.Enabled != z.Enabled {
			changed = append(changed, z.Zone)
		}
	}
	return changed
}