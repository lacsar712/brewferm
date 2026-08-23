package clock

import (
	"context"
	"testing"
	"time"
)

func TestProcessClockAdvance(t *testing.T) {
	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	pc := NewProcessClock(start, time.Millisecond)
	if !pc.Now().Equal(start) {
		t.Fatal("start mismatch")
	}
	pc.Advance(time.Hour)
	if pc.Now().Sub(start) != time.Hour {
		t.Fatal("advance failed")
	}
}

func TestWindowElapsed(t *testing.T) {
	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	pc := NewProcessClock(start, time.Millisecond)
	if !WindowElapsed(pc, start, time.Minute) {
		t.Fatal("window should be active at start")
	}
	pc.Advance(30 * time.Second)
	if !WindowElapsed(pc, start, time.Minute) {
		t.Fatal("should be within window")
	}
	pc.Advance(31 * time.Second)
	if WindowElapsed(pc, start, time.Minute) {
		t.Fatal("window should be expired")
	}
}

func TestWaitUntilContext(t *testing.T) {
	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	pc := NewProcessClock(start, time.Millisecond)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := WaitUntilContext(ctx, pc, start.Add(time.Hour)); err == nil {
		t.Fatal("expected cancel")
	}
}