package ferment

import (
	"sync"

	"github.com/lacsar712/brewferm/internal/clock"
)

type HoldController struct {
	mu   sync.Mutex
	clk  clock.Clock
	win  Window
	active bool
}

func NewHoldController(clk clock.Clock) *HoldController {
	return &HoldController{clk: clk}
}

func (h *HoldController) Arm(w Window) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.win = w
	h.active = true
}

func (h *HoldController) Active() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if !h.active {
		return false
	}
	if !h.win.Active(h.clk) {
		h.active = false
		return false
	}
	return true
}

func (h *HoldController) Window() Window {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.win
}

func (h *HoldController) Clear() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.active = false
}