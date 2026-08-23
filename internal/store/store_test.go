package store

import (
	"testing"
	"time"

	"github.com/lacsar712/brewferm/internal/model"
)

func TestMemoryTank(t *testing.T) {
	m := NewMemory()
	snap := model.TankSnapshot{ID: "FV-01", State: model.TankFerment, UpdatedAt: time.Now()}
	m.PutTank(snap)
	got, ok := m.GetTank("FV-01")
	if !ok || got.State != model.TankFerment {
		t.Fatal("tank missing")
	}
}

func TestSnapshotBuilder(t *testing.T) {
	b := NewSnapshotBuilder("FV-01").State(model.TankFerment).CO2(12.5)
	snap := b.Build(time.Now())
	if snap.CO2PSI != 12.5 {
		t.Fatal("co2")
	}
}

func TestScheduleActiveEntry(t *testing.T) {
	ss := NewScheduleStore(NewMemory())
	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	s := model.FermentSchedule{
		ID: "sch-1",
		Entries: []model.FermentScheduleEntry{
			{ID: "e1", Start: start, End: start.Add(time.Hour), HoldCelsius: 12},
		},
	}
	entry, ok := ss.ActiveEntry(s, start.Add(30*time.Minute))
	if !ok || entry.HoldCelsius != 12 {
		t.Fatal("active entry")
	}
}