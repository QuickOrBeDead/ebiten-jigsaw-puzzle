package common

import (
	"math"
	"testing"
)

func TestTweenLifecycleAndClamping(t *testing.T) {
	var tw Tween
	tw.Start(10, 110, 0.20, EaseOutCubic)

	if !tw.Active() {
		t.Fatal("expected tween to be active after Start")
	}
	if got := tw.Value(); got != 10 {
		t.Fatalf("expected initial value 10, got %v", got)
	}

	// Simulate waking from 1 TPS idle (1.0s dt should clamp to maxTweenDt = 0.05s)
	if !tw.Update(1.0) {
		t.Fatal("expected tween to still be active after clamped 1.0s step")
	}
	if got := tw.Progress(); math.Abs(got-0.25) > 1e-6 {
		t.Fatalf("expected clamped progress 0.25, got %v", got)
	}

	// Advance remaining 0.15s in 3 steps of 0.05s
	tw.Update(0.05)
	tw.Update(0.05)
	stillActive := tw.Update(0.05)
	if stillActive || tw.Active() {
		t.Fatal("expected tween to finish after total 0.20s")
	}
	if got := tw.Value(); got != 110 {
		t.Fatalf("expected final value 110, got %v", got)
	}
}

func TestTweenDelayed(t *testing.T) {
	var tw Tween
	tw.StartDelayed(0, 1, 0.10, 0.10, EaseOutBack)

	tw.Update(0.05)
	if got := tw.Value(); got != 0 {
		t.Fatalf("expected value 0 during delay, got %v", got)
	}
	tw.Update(0.05) // now at 0.10 (delay complete)
	tw.Update(0.05) // half-way through 0.10 duration
	if got := tw.Value(); got <= 0 {
		t.Fatalf("expected positive value after delay, got %v", got)
	}
	tw.Update(0.05)
	if tw.Active() || tw.Value() != 1 {
		t.Fatalf("expected tween to finish at 1, got active=%v val=%v", tw.Active(), tw.Value())
	}
}
