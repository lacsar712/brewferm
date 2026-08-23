package ferment

import (
	"sync"
	"time"

	"github.com/lacsar712/brewferm/internal/clock"
	"github.com/lacsar712/brewferm/internal/model"
)

// HoldKind distinguishes mash rest from ferment diacetyl/hold phases.
type HoldKind string

const (
	HoldMash    HoldKind = "mash"
	HoldFerment HoldKind = "ferment"
)

// PhaseHold binds a temperature window to a mash or ferment rest.
type PhaseHold struct {
	Kind    HoldKind
	Window  Window
	MinTemp float64
	MaxTemp float64
	Label   string
}

func (h PhaseHold) Compliant(reading model.TempReading) bool {
	if !h.Window.Contains(reading) {
		return false
	}
	return reading.Celsius >= h.MinTemp && reading.Celsius <= h.MaxTemp
}

// MashHoldScheduler sequences mash and ferment hold windows.
type MashHoldScheduler struct {
	mu     sync.Mutex
	clk    clock.Clock
	phases []PhaseHold
	active int
}

func NewMashHoldScheduler(clk clock.Clock) *MashHoldScheduler {
	return &MashHoldScheduler{clk: clk}
}

func (s *MashHoldScheduler) Arm(phases []PhaseHold) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.phases = make([]PhaseHold, len(phases))
	copy(s.phases, phases)
	s.active = 0
}

func (s *MashHoldScheduler) Current() (PhaseHold, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active >= len(s.phases) {
		return PhaseHold{}, false
	}
	return s.phases[s.active], true
}

func (s *MashHoldScheduler) Evaluate(reading model.TempReading) (compliant bool, phase PhaseHold, ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active >= len(s.phases) {
		return false, PhaseHold{}, false
	}
	phase = s.phases[s.active]
	if !phase.Window.Active(s.clk) {
		return false, phase, true
	}
	return phase.Compliant(reading), phase, true
}

func (s *MashHoldScheduler) Advance() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active+1 >= len(s.phases) {
		return false
	}
	s.active++
	return true
}

func (s *MashHoldScheduler) ActiveKind() HoldKind {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active >= len(s.phases) {
		return ""
	}
	return s.phases[s.active].Kind
}

func (s *MashHoldScheduler) Remaining() (time.Duration, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active >= len(s.phases) {
		return 0, false
	}
	return s.phases[s.active].Window.Remaining(s.clk), true
}

func (s *MashHoldScheduler) PhaseCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.phases)
}

func (s *MashHoldScheduler) CompletedPhases() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.active
}

// MashFermentWindows builds default mash saccharification and ferment hold phases.
func MashFermentWindows(clk clock.Clock, mashC, fermentC float64, mashDur, fermentDur time.Duration) []PhaseHold {
	now := clk.Now()
	return []PhaseHold{
		{
			Kind: HoldMash, Label: "saccharification",
			Window: NewWindow(now, mashDur, mashC),
			MinTemp: mashC - 1.0, MaxTemp: mashC + 0.5,
		},
		{
			Kind: HoldFerment, Label: "ferment-rest",
			Window: NewWindow(now.Add(mashDur), fermentDur, fermentC),
			MinTemp: fermentC - 0.5, MaxTemp: fermentC + 0.5,
		},
	}
}
