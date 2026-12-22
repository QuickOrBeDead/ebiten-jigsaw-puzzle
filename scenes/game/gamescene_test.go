package game

import (
	"testing"
	"time"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/common"
	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/piece"
	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/puzzle"
)

func TestGameSceneCalculateFinalScoreAndMultipliers(t *testing.T) {
	puz := &puzzle.Puzzle{PieceCount: 60}
	gi := common.NewGameImage()
	g := &GameScene{
		gameImage:   gi,
		puzzle:      puz,
		score:       4000, // base=3000, combo=1000
		moves:       59,   // minMoves = 60 - 1 -> 100% efficiency
		startTime:   100,
		endTime:     220,
		ghostViewed: false,
		hintsUsed:   0,
	}

	g.calculateFinalScore()

	// completionBonus = 60*25 = 1500, efficiencyBonus = 60*20*1.0 = 1200
	// subtotal = 4000 + 1500 + 1200 = 6700; multiplier = 1.0 + 0.05 + 0.10 = 1.15
	// finalScore = round(6700 * 1.15) = 7705
	if g.scoreSummary.baseScore != 3000 || g.scoreSummary.comboBonus != 1000 {
		t.Fatalf("unexpected base/combo: %+v", g.scoreSummary)
	}
	if g.scoreSummary.efficiencyPct != 100 || g.scoreSummary.efficiencyBonus != 1200 {
		t.Fatalf("unexpected efficiency: %+v", g.scoreSummary)
	}
	if g.scoreSummary.finalScore != 7705 || g.score != 7705 {
		t.Fatalf("expected finalScore=7705, got summary=%d scene=%d", g.scoreSummary.finalScore, g.score)
	}
	if g.scoreSummary.stars != 1 {
		t.Fatalf("expected 1 star, got %d", g.scoreSummary.stars)
	}
}

func TestGameSceneTimerAndCompletion(t *testing.T) {
	p := &piece.Piece{Id: 1, GroupId: 1}
	grp := &piece.PieceGroup{Id: 1, Pieces: []*piece.Piece{p}}
	puz := puzzle.NewPuzzle([]*piece.Piece{p}, []*piece.PieceGroup{grp}, 1, 1)

	// Make puzzle unsolved initially by adding a second group.
	p2 := &piece.Piece{Id: 2, GroupId: 2}
	grp2 := &piece.PieceGroup{Id: 2, Pieces: []*piece.Piece{p2}}
	unsolvedPuz := puzzle.NewPuzzle([]*piece.Piece{p, p2}, []*piece.PieceGroup{grp, grp2}, 1, 2)

	g := &GameScene{
		gameImage: common.NewGameImage(),
		puzzle:    unsolvedPuz,
		startTime: 1000,
	}

	g.updateProgress(time.Unix(1065, 0))
	if g.getElapsedTime() != "01:05" {
		t.Fatalf("expected elapsed 01:05, got %q", g.getElapsedTime())
	}
	if g.isPuzzleCompleted {
		t.Fatal("expected puzzle not completed yet")
	}

	// Swap in solved 1-group puzzle and verify completion.
	g.puzzle = puz
	g.updateProgress(time.Unix(1070, 0))
	if !g.isPuzzleCompleted || g.endTime != 1070 || g.getElapsedTime() != "01:10" {
		t.Fatalf("unexpected completion state: completed=%v endTime=%d elapsed=%q", g.isPuzzleCompleted, g.endTime, g.getElapsedTime())
	}
}
