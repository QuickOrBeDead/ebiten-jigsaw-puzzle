package edge

import "testing"

func TestGetEdgeType(t *testing.T) {
	tests := []struct {
		in   float32
		want EdgeType
	}{
		{0, EdgeFlat},
		{0.5, EdgeTab},
		{0.001, EdgeTab},
		{-0.5, EdgeBlank},
		{-0.001, EdgeBlank},
	}

	for _, tc := range tests {
		if got := GetEdgeType(tc.in); got != tc.want {
			t.Errorf("GetEdgeType(%v) = %v, want %v", tc.in, got, tc.want)
		}
	}
}
