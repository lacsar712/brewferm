package ferment

import (
	"fmt"

	"github.com/lacsar712/brewferm/internal/model"
)

type Zone struct {
	ID      model.ZoneID
	Tank    model.TankID
	Enabled bool
	Ready   bool
}

type ZoneTable struct {
	tank  model.TankID
	zones []Zone
}

func NewZoneTable(tank model.TankID, count int) (*ZoneTable, error) {
	if count < 1 {
		return nil, fmt.Errorf("zone count %d", count)
	}
	zt := &ZoneTable{tank: tank}
	for i := 0; i < count; i++ {
		zt.zones = append(zt.zones, Zone{
			ID: model.ZoneID(fmt.Sprintf("zone-%d", i+1)),
			Tank: tank, Enabled: true,
		})
	}
	return zt, nil
}

func (zt *ZoneTable) Zones() []Zone {
	out := make([]Zone, len(zt.zones))
	copy(out, zt.zones)
	return out
}

func (zt *ZoneTable) Prime(id model.ZoneID) error {
	for i := range zt.zones {
		if zt.zones[i].ID == id {
			zt.zones[i].Ready = true
			return nil
		}
	}
	return model.Wrap("zone", string(id), model.ErrNotFound)
}

func (zt *ZoneTable) EnabledCount() int {
	n := 0
	for _, z := range zt.zones {
		if z.Enabled {
			n++
		}
	}
	return n
}