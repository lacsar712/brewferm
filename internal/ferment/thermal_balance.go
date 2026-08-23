package ferment

import (
	"math"

	"github.com/lacsar712/brewferm/internal/model"
)

// ZoneThermal tracks per-zone temperature and flow for balancing.
type ZoneThermal struct {
	Zone    model.ZoneID
	Reading model.TempReading
	Target  float64
	FlowLPM float64
}

// ThermalBalancer redistributes glycol flow to equalize zone temperatures.
type ThermalBalancer struct {
	zones    map[model.ZoneID]ZoneThermal
	maxDelta float64
	baseLPM  float64
	tolPct   float64
}

func NewThermalBalancer(baseLPM, tolPct, maxDelta float64) *ThermalBalancer {
	return &ThermalBalancer{
		zones: make(map[model.ZoneID]ZoneThermal),
		baseLPM: baseLPM, tolPct: tolPct, maxDelta: maxDelta,
	}
}

func (tb *ThermalBalancer) Update(zone model.ZoneID, reading model.TempReading, target, flow float64) {
	tb.zones[zone] = ZoneThermal{
		Zone: zone, Reading: reading, Target: target, FlowLPM: flow,
	}
}

func (tb *ThermalBalancer) ZoneCount() int { return len(tb.zones) }

func (tb *ThermalBalancer) Spread() float64 {
	if len(tb.zones) < 2 {
		return 0
	}
	var minC, maxC float64
	first := true
	for _, zt := range tb.zones {
		c := zt.Reading.Celsius
		if first {
			minC, maxC = c, c
			first = false
			continue
		}
		if c < minC {
			minC = c
		}
		if c > maxC {
			maxC = c
		}
	}
	return maxC - minC
}

func (tb *ThermalBalancer) NeedsBalance() bool {
	return tb.Spread() > tb.maxDelta
}

func (tb *ThermalBalancer) MeanTemp() float64 {
	if len(tb.zones) == 0 {
		return 0
	}
	var sum float64
	for _, zt := range tb.zones {
		sum += zt.Reading.Celsius
	}
	return sum / float64(len(tb.zones))
}

// Adjustments computes per-zone glycol setpoints to pull hot zones down and cold zones up.
func (tb *ThermalBalancer) Adjustments() map[model.ZoneID]model.GlycolSetpoint {
	out := make(map[model.ZoneID]model.GlycolSetpoint, len(tb.zones))
	mean := tb.MeanTemp()
	for id, zt := range tb.zones {
		delta := zt.Reading.Celsius - mean
		factor := 1.0 + clamp(delta/tb.maxDelta, -0.3, 0.3)
		lpm := tb.baseLPM * factor
		if lpm < 0 {
			lpm = 0
		}
		out[id] = model.GlycolSetpoint{LitersPerMinute: lpm, TolerancePct: tb.tolPct}
	}
	return out
}

func (tb *ThermalBalancer) Hottest() (ZoneThermal, bool) {
	var hottest ZoneThermal
	found := false
	for _, zt := range tb.zones {
		if !found || zt.Reading.Celsius > hottest.Reading.Celsius {
			hottest = zt
			found = true
		}
	}
	return hottest, found
}

func (tb *ThermalBalancer) Coldest() (ZoneThermal, bool) {
	var coldest ZoneThermal
	found := false
	for _, zt := range tb.zones {
		if !found || zt.Reading.Celsius < coldest.Reading.Celsius {
			coldest = zt
			found = true
		}
	}
	return coldest, found
}

func (tb *ThermalBalancer) Deviation(zone model.ZoneID) float64 {
	zt, ok := tb.zones[zone]
	if !ok {
		return math.NaN()
	}
	return zt.Reading.Celsius - zt.Target
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
