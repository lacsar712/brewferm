package interlock

import (
	"context"
	"testing"
	"time"

	"github.com/lacsar712/brewferm/internal/model"
)

func TestValveLock(t *testing.T) {
	now := time.Now()
	lock := NewValveLock(func() time.Time { return now })
	release, ok := lock.TryAcquire("v1", time.Second)
	if !ok {
		t.Fatal("acquire failed")
	}
	_, ok2 := lock.TryAcquire("v1", time.Second)
	if ok2 {
		t.Fatal("double acquire")
	}
	release()
	_, ok3 := lock.TryAcquire("v1", time.Second)
	if !ok3 {
		t.Fatal("reacquire failed")
	}
}

func TestGuard(t *testing.T) {
	state := model.TankFerment
	g := NewGuard(NoFaultState(func() model.TankState { return state }))
	if err := g.Check(context.Background(), "FV-01"); err != nil {
		t.Fatal(err)
	}
	state = model.TankFault
	if err := g.Check(context.Background(), "FV-01"); err == nil {
		t.Fatal("expected fault")
	}
}

func TestWithLeaseCancel(t *testing.T) {
	lock := NewValveLock(time.Now)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := lock.WithLease(ctx, "v2", time.Second, func() error { return nil })
	if err == nil {
		t.Fatal("expected cancel")
	}
}