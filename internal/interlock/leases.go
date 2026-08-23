package interlock

import (
	"sync"
	"time"

	"github.com/lacsar712/brewferm/internal/model"
)

type tankLease struct {
	holder string
	until  time.Time
}

type TankLeaseRegistry struct {
	mu   sync.Mutex
	now  func() time.Time
	held map[model.TankID]tankLease
}

func NewTankLeaseRegistry(now func() time.Time) *TankLeaseRegistry {
	if now == nil {
		now = time.Now
	}
	return &TankLeaseRegistry{now: now, held: make(map[model.TankID]tankLease)}
}

func (r *TankLeaseRegistry) Require(tank model.TankID, holder string, ttl time.Duration) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := r.now()
	if ex, ok := r.held[tank]; ok && now.Before(ex.until) && ex.holder != holder {
		return model.Wrap("tank_lease", "busy", model.ErrInterlock)
	}
	r.held[tank] = tankLease{holder: holder, until: now.Add(ttl)}
	return nil
}

func (r *TankLeaseRegistry) ReleaseHolder(tank model.TankID, holder string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if ex, ok := r.held[tank]; ok && ex.holder == holder {
		delete(r.held, tank)
	}
}

func (r *TankLeaseRegistry) HeldByOther(tank model.TankID, holder string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	ex, ok := r.held[tank]
	if !ok {
		return false
	}
	return r.now().Before(ex.until) && ex.holder != holder
}
