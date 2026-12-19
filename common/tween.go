package common

import "math"

// EasingFunc maps normalized time t in [0, 1] to an eased progress value.
type EasingFunc func(t float64) float64

func EaseLinear(t float64) float64 { return t }

func EaseOutCubic(t float64) float64 {
	inv := 1 - t
	return 1 - inv*inv*inv
}

func EaseOutBack(t float64) float64 {
	const c1 = 1.70158
	const c3 = c1 + 1
	u := t - 1
	return 1 + c3*u*u*u + c1*u*u
}

func EaseInOutQuad(t float64) float64 {
	if t < 0.5 {
		return 2 * t * t
	}
	return 1 - math.Pow(-2*t+2, 2)/2
}

const maxTweenDt = 0.05

// Tween interpolates a scalar value over a finite duration.
// It clamps dt per step so waking from 1 TPS idle never skips frames.
type Tween struct {
	from     float64
	to       float64
	duration float64
	elapsed  float64
	delay    float64
	ease     EasingFunc
	active   bool
}

func (tw *Tween) Start(from, to, duration float64, ease EasingFunc) {
	tw.StartDelayed(from, to, duration, 0, ease)
}

func (tw *Tween) StartDelayed(from, to, duration, delay float64, ease EasingFunc) {
	if ease == nil {
		ease = EaseLinear
	}
	tw.from = from
	tw.to = to
	tw.duration = duration
	tw.delay = max(0, delay)
	tw.elapsed = 0
	tw.ease = ease
	tw.active = duration > 0
	if !tw.active {
		tw.elapsed = duration
	}
}

func (tw *Tween) Stop() {
	tw.active = false
}

func (tw *Tween) Active() bool {
	return tw.active
}

// Update advances the tween by dt seconds and returns true while still active.
func (tw *Tween) Update(dt float64) bool {
	if !tw.active {
		return false
	}
	if dt < 0 {
		dt = 0
	} else if dt > maxTweenDt {
		dt = maxTweenDt
	}
	tw.elapsed += dt
	if tw.elapsed >= tw.delay+tw.duration {
		tw.elapsed = tw.delay + tw.duration
		tw.active = false
		return false
	}
	return true
}

// Progress returns normalized [0, 1] progress after any initial delay.
func (tw *Tween) Progress() float64 {
	if tw.duration <= 0 {
		return 1
	}
	t := (tw.elapsed - tw.delay) / tw.duration
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	return t
}

// Value returns the current interpolated value.
func (tw *Tween) Value() float64 {
	if !tw.active && tw.duration <= 0 {
		return tw.to
	}
	t := tw.Progress()
	if t == 0 {
		return tw.from
	}
	if t == 1 {
		return tw.to
	}
	ease := tw.ease
	if ease == nil {
		ease = EaseLinear
	}
	return tw.from + (tw.to-tw.from)*ease(t)
}
