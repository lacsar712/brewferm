package ferment

import (
	"context"
	"testing"
	"time"

	"github.com/lacsar712/brewferm/internal/clock"
	"github.com/lacsar712/brewferm/internal/model"
)

func TestHoldWindow(t *testing.T) {
	start := time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC)
	pc := clock.NewProcessClock(start, time.Millisecond)
	w := NewWindow(start, time.Minute, 12.0)
	if !w.Active(pc) {
		t.Fatal("should be active at start")
	}
	pc.Advance(2 * time.Minute)
	if w.Active(pc) {
		t.Fatal("should be expired")
	}
}

func TestCO2Controller(t *testing.T) {
	c := NewCO2Controller(8, 18)
	if err := c.SetTarget(20); err == nil {
		t.Fatal("expected range error")
	}
	if err := c.SetTarget(12); err != nil {
		t.Fatal(err)
	}
	c.Observe(12.5)
	if !c.WithinBand() {
		t.Fatal("within band")
	}
}

func TestSensorBank(t *testing.T) {
	pc := clock.NewProcessClock(time.Now(), time.Millisecond)
	b := NewSensorBank(pc)
	b.RecordTemp("t1", 18.5)
	r, ok := b.LatestTemp("t1")
	if !ok || r.Celsius != 18.5 {
		t.Fatal("temp missing")
	}
}

func TestZoneTable(t *testing.T) {
	zt, err := NewZoneTable("FV-01", 3)
	if err != nil {
		t.Fatal(err)
	}
	if zt.EnabledCount() != 3 {
		t.Fatal("count")
	}
	if err := zt.Prime("zone-1"); err != nil {
		t.Fatal(err)
	}
}

func TestProfile(t *testing.T) {
	p := NewProfile("FV-01")
	now := time.Now()
	p.Append(now, 18, 12, "primary")
	pt, ok := p.Latest()
	if !ok || pt.Celsius != 18 {
		t.Fatal("profile")
	}
	_ = context.Background()
}

func TestCO2Validate(t *testing.T) {
	c := NewCO2Controller(8, 18)
	c.Observe(5)
	if err := c.Validate(context.Background()); err == nil {
		t.Fatal("expected co2 range error")
	}
}

func TestWithinHold(t *testing.T) {
	start := time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC)
	w := NewWindow(start, time.Hour, 12.0)
	r := model.TempReading{Sensor: "t1", Celsius: 12.2, At: start.Add(10 * time.Minute)}
	if !w.WithinHold(r) {
		t.Fatal("within hold band")
	}
}
