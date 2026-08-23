package fsm

import (
	"context"
)

type FermentTransitionHook func(ctx context.Context, from, to FermentState, event string) error

type FermentHookChain struct {
	before []FermentTransitionHook
	after  []FermentTransitionHook
}

func NewFermentHookChain() *FermentHookChain { return &FermentHookChain{} }

func (h *FermentHookChain) OnBefore(fn FermentTransitionHook) { h.before = append(h.before, fn) }
func (h *FermentHookChain) OnAfter(fn FermentTransitionHook)  { h.after = append(h.after, fn) }

func (h *FermentHookChain) RunBefore(ctx context.Context, from, to FermentState, event string) error {
	for _, fn := range h.before {
		if err := fn(ctx, from, to, event); err != nil {
			return err
		}
	}
	return nil
}

func (h *FermentHookChain) RunAfter(ctx context.Context, from, to FermentState, event string) error {
	for _, fn := range h.after {
		if err := fn(ctx, from, to, event); err != nil {
			return err
		}
	}
	return nil
}

var FermentValvePulse func()

func RegisterFermentValveHook(chain *FermentHookChain) {
	chain.OnAfter(func(ctx context.Context, from, to FermentState, event string) error {
		_ = ctx
		_ = from
		_ = to
		_ = event
		if FermentValvePulse != nil {
			FermentValvePulse()
		}
		return nil
	})
}
