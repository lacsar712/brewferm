package store

import (
	"sync"

	"github.com/lacsar712/brewferm/internal/model"
)

type Memory struct {
	mu        sync.RWMutex
	tanks     map[model.TankID]model.TankSnapshot
	schedules map[model.ScheduleID]model.FermentSchedule
}

func NewMemory() *Memory {
	return &Memory{
		tanks:     make(map[model.TankID]model.TankSnapshot),
		schedules: make(map[model.ScheduleID]model.FermentSchedule),
	}
}

func (m *Memory) PutTank(snap model.TankSnapshot) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tanks[snap.ID] = snap
}

func (m *Memory) GetTank(id model.TankID) (model.TankSnapshot, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	s, ok := m.tanks[id]
	return s, ok
}

func (m *Memory) PutSchedule(s model.FermentSchedule) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.schedules[s.ID] = s
}

func (m *Memory) GetSchedule(id model.ScheduleID) (model.FermentSchedule, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	s, ok := m.schedules[id]
	return s, ok
}

func (m *Memory) ListTanks() []model.TankSnapshot {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]model.TankSnapshot, 0, len(m.tanks))
	for _, v := range m.tanks {
		out = append(out, v)
	}
	return out
}