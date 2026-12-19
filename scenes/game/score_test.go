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

func TestHUDStars(t *testing.T) {
	tests := []struct {
		pieces int
		score  int32
		pct    int
		want   int
	}{
		{60, 0, 0, 0},
		{60, 2950, 50, 0},
		{60, 3000, 50, 1},
		{60, 2950, 100, 1},
		{60, 10000, 50, 2},
		{60, 20000, 50, 3},
		{90, 4450, 50, 0},
		{90, 4500, 50, 1},
		{120, 5950, 50, 0},
		{120, 6000, 50, 1},
	}

	for _, tc := range tests {
		hud := newGameHUD(nil)
		hud.SetPieceCount(tc.pieces)
		hud.SetScore(tc.score)
		hud.SetProgress(tc.pct)
		if hud.stars != tc.want {
			t.Errorf("HUD stars(pieces=%d, score=%d, pct=%d) = %d, want %d", tc.pieces, tc.score, tc.pct, hud.stars, tc.want)
		}
	}
}

func TestStarBarPositions(t *testing.T) {
	pos60 := starBarPositions(60)
	if pos60 != [3]float32{0.15, 0.5, 1.0} {
		t.Errorf("starBarPositions(60) = %v, want [0.15 0.5 1]", pos60)
	}
	pos120 := starBarPositions(120)
	if pos120 != [3]float32{0.15, 0.75, 1.0} {
		t.Errorf("starBarPositions(120) = %v, want [0.15 0.75 1]", pos120)
	}
}
