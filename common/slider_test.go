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
