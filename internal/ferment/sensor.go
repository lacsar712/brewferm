package ferment

import (
	"sync"

	"github.com/lacsar712/brewferm/internal/clock"
	"github.com/lacsar712/brewferm/internal/model"
)

type SensorBank struct {
	mu    sync.RWMutex
	clk   clock.Clock
	temps map[model.SensorID]model.TempReading
	co2   map[model.SensorID]model.CO2Reading
}

func NewSensorBank(clk clock.Clock) *SensorBank {
	return &SensorBank{clk: clk, temps: make(map[model.SensorID]model.TempReading), co2: make(map[model.SensorID]model.CO2Reading)}
}

func (b *SensorBank) RecordTemp(id model.SensorID, celsius float64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.temps[id] = model.TempReading{Sensor: id, Celsius: celsius, At: b.clk.Now()}
}

func (b *SensorBank) RecordCO2(id model.SensorID, psi float64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.co2[id] = model.CO2Reading{Sensor: id, PSI: psi, At: b.clk.Now()}
}

func (b *SensorBank) LatestTemp(id model.SensorID) (model.TempReading, bool) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	r, ok := b.temps[id]
	return r, ok
}

func (b *SensorBank) LatestCO2(id model.SensorID) (model.CO2Reading, bool) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	r, ok := b.co2[id]
	return r, ok
}

func (b *SensorBank) AllTemps() []model.TempReading {
	b.mu.RLock()
	defer b.mu.RUnlock()
	out := make([]model.TempReading, 0, len(b.temps))
	for _, v := range b.temps {
		out = append(out, v)
	}
	return out
}