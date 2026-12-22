package common

import "testing"

func TestSliderDivisionGuards(t *testing.T) {
	// Zero/negative step must not divide by zero.
	s := NewSlider(0, 0, 200, 30, 0, 100, 0)
	if s.Step != 1 {
		t.Fatalf("expected Step normalized to 1, got %d", s.Step)
	}
	s.Step = 0
	s.setValueFromX(100)
	if s.Value < s.Min || s.Value > s.Max {
		t.Fatalf("expected Value in [%d, %d], got %d", s.Min, s.Max, s.Value)
	}

	// Equal Min and Max must not produce NaN.
	flat := NewSlider(10, 0, 200, 30, 50, 50, 5)
	if got := flat.thumbCenterX(); got != flat.trackLeft() {
		t.Fatalf("expected thumbCenterX=%v when Max==Min, got %v", flat.trackLeft(), got)
	}
	flat.setValueFromX(150)
	if flat.Value != 50 {
		t.Fatalf("expected Value=50 when Max==Min, got %d", flat.Value)
	}
}

func TestSliderSteppingAndClamping(t *testing.T) {
	s := NewSlider(0, 0, 224, 30, 0, 100, 10)
	if s.Value != 60 {
		t.Fatalf("expected initial Value=60, got %d", s.Value)
	}

	// Clamp below Min and above Max.
	s.setValueFromX(s.trackLeft() - 50)
	if s.Value != 0 {
		t.Fatalf("expected Value clamped to 0, got %d", s.Value)
	}
	s.setValueFromX(s.trackRight() + 50)
	if s.Value != 100 {
		t.Fatalf("expected Value clamped to 100, got %d", s.Value)
	}

	// Rounding to nearest step (10): 34% of track -> 30, 36% -> 40.
	tw := s.trackWidth()
	s.setValueFromX(s.trackLeft() + 0.34*tw)
	if s.Value != 30 {
		t.Fatalf("expected Value=30 at 34%%, got %d", s.Value)
	}
	s.setValueFromX(s.trackLeft() + 0.36*tw)
	if s.Value != 40 {
		t.Fatalf("expected Value=40 at 36%%, got %d", s.Value)
	}

	// thumbCenterX at Min, Mid, Max.
	s.Value = 50
	wantMid := s.trackLeft() + 0.5*tw
	if got := s.thumbCenterX(); got != wantMid {
		t.Fatalf("expected thumbCenterX=%v at 50, got %v", wantMid, got)
	}
}
