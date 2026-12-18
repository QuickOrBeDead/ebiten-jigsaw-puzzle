package game

import "testing"

func TestStarsForScore(t *testing.T) {
	tests := []struct {
		pieces int
		score  int32
		want   int
	}{
		{60, 4450, 1},
		{60, 9999, 1},
		{60, 10000, 2},
		{60, 19999, 2},
		{60, 20000, 3},
		{90, 19999, 1},
		{90, 20000, 2},
		{90, 29999, 2},
		{90, 30000, 3},
		{120, 29999, 1},
		{120, 30000, 2},
		{120, 39999, 2},
		{120, 40000, 3},
	}

	for _, tc := range tests {
		if got := starsForScore(tc.pieces, tc.score); got != tc.want {
			t.Errorf("starsForScore(%d, %d) = %d, want %d", tc.pieces, tc.score, got, tc.want)
		}
	}
}
