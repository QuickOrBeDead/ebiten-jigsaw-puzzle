package game

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/common"
	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/piece"
	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/puzzle"
	"github.com/hajimehoshi/ebiten/v2/vector"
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

func TestStepAutoPlaySnapsPiecesAcrossUpdateTicks(t *testing.T) {
	mask := image.NewAlpha(image.Rect(0, 0, 100, 100))
	for y := 0; y < 100; y++ {
		for x := 0; x < 100; x++ {
			mask.SetAlpha(x, y, color.Alpha{A: 255})
		}
	}
	var pth vector.Path
	pth.MoveTo(0, 0)
	pth.LineTo(100, 0)
	pth.LineTo(100, 100)
	pth.LineTo(0, 100)
	pth.Close()

	geo := &piece.PieceGeometry{
		Path:      &pth,
		Size:      common.Size{W: 100, H: 100},
		BoxSize:   common.Size{W: 100, H: 100},
		PieceSize: common.Size{W: 100, H: 100},
	}

	// Build pieces with HitMask via NewPiece-like fields: use FindSnapMove + Update + StepAutoPlay.
	p1 := newAutoTestPiece(1, 1, 50, common.HeaderHeight+50, [4]piece.PieceId{0, 2, 0, 0}, geo, mask)
	p2 := newAutoTestPiece(2, 2, 320, common.HeaderHeight+240, [4]piece.PieceId{0, 0, 0, 1}, geo, mask)
	g1 := piece.NewPieceGroup(1, p1)
	g2 := piece.NewPieceGroup(2, p2)
	puz := puzzle.NewPuzzle([]*piece.Piece{p1, p2}, []*piece.PieceGroup{g1, g2}, 1, 2)

	g := &GameScene{
		gameImage: common.NewGameImage(),
		puzzle:    puz,
		frame:     common.NewCachedLayer(0, 0, common.ScreenWidth, common.ScreenHeight),
		startTime: time.Now().Unix(),
	}

	for tick := 0; tick <= 45; tick++ {
		// Simulate main loop: Update() runs updateBoard(), then StepAutoPlay(tick).
		g.updateBoard(0, 0, false)
		g.StepAutoPlay(tick)
	}

	if puz.GroupCount() != 1 || !puz.IsSolved() {
		t.Fatalf("expected StepAutoPlay to snap pieces into 1 group across Update ticks, got GroupCount=%d", puz.GroupCount())
	}
}

func newAutoTestPiece(id piece.PieceId, gid piece.GroupId, x, y int, neighbors [4]piece.PieceId, geo *piece.PieceGeometry, mask *image.Alpha) *piece.Piece {
	p := &piece.Piece{
		Id:        id,
		GroupId:   gid,
		Pos:       image.Point{X: x, Y: y},
		Neighbors: neighbors,
		Geo:       geo,
	}
	p.SetHitMask(mask)
	return p
}
