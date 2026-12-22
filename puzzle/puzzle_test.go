package puzzle

import (
	"image"
	"testing"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/common"
	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/edge"
	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/piece"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func newTestPiece(id piece.PieceId, groupId piece.GroupId, x, y int, neighbors [4]piece.PieceId) *piece.Piece {
	var pth vector.Path
	pth.MoveTo(0, 0)
	pth.LineTo(100, 0)
	pth.LineTo(100, 100)
	pth.LineTo(0, 100)
	pth.Close()

	return &piece.Piece{
		Id:        id,
		GroupId:   groupId,
		Pos:       image.Point{X: x, Y: y},
		Neighbors: neighbors,
		Geo: &piece.PieceGeometry{
			Path:      &pth,
			Size:      common.Size{W: 100, H: 100},
			BoxSize:   common.Size{W: 100, H: 100},
			PieceSize: common.Size{W: 100, H: 100},
		},
	}
}

func TestHandleDraggedPieceSnappingAnchorsStationaryAndMergesMultiple(t *testing.T) {
	// 1x3 horizontal puzzle:
	//   [1] -- [2] -- [3]
	// Groups 1 and 3 are stationary at x=0 and x=200.
	// Group 2 (dragged) is dropped at x=103, y=2 (within 5px of both 1 and 3).
	p1 := newTestPiece(1, 1, 0, 0, [4]piece.PieceId{0, 2, 0, 0})
	p2 := newTestPiece(2, 2, 103, 2, [4]piece.PieceId{0, 3, 0, 1})
	p3 := newTestPiece(3, 3, 200, 0, [4]piece.PieceId{0, 0, 0, 2})

	g1 := piece.NewPieceGroup(1, p1)
	g2 := piece.NewPieceGroup(2, p2)
	g3 := piece.NewPieceGroup(3, p3)

	puz := NewPuzzle([]*piece.Piece{p1, p2, p3}, []*piece.PieceGroup{g1, g2, g3}, 1, 3)
	puz.activeGroup = g2.Id

	puz.HandleDraggedPieceSnapping(0, 0)

	if puz.GroupCount() != 1 {
		t.Fatalf("expected all 3 groups to merge in one drop, got GroupCount=%d", puz.GroupCount())
	}
	if !puz.IsSolved() {
		t.Fatalf("expected puzzle to be solved after merging all 3 pieces")
	}

	// Stationary piece p1 must stay anchored at (0, 0); dragged p2 must snap to (100, 0).
	if p1.Pos != (image.Point{X: 0, Y: 0}) {
		t.Fatalf("expected stationary piece p1 anchored at (0,0), got %v", p1.Pos)
	}
	if p2.Pos != (image.Point{X: 100, Y: 0}) {
		t.Fatalf("expected dragged piece p2 snapped to (100,0), got %v", p2.Pos)
	}
	if p3.Pos != (image.Point{X: 200, Y: 0}) {
		t.Fatalf("expected stationary piece p3 aligned at (200,0), got %v", p3.Pos)
	}
	if p2.GetNeighbor(edge.Left) != 0 || p2.GetNeighbor(edge.Right) != 0 {
		t.Fatalf("expected merged piece p2 neighbors cleared, got %v", p2.Neighbors)
	}
}

func TestFindClosestDivisorsNoPanic(t *testing.T) {
	tests := []struct {
		in     int
		wantD1 int
		wantD2 int
	}{
		{-5, 1, 1},
		{0, 1, 1},
		{1, 1, 1},
		{7, 7, 1},
		{12, 4, 3},
		{60, 10, 6},
	}
	for _, tc := range tests {
		d1, d2 := findClosestDivisors(tc.in)
		if d1 != tc.wantD1 || d2 != tc.wantD2 {
			t.Errorf("findClosestDivisors(%d) = (%d, %d), want (%d, %d)", tc.in, d1, d2, tc.wantD1, tc.wantD2)
		}
	}
}

func TestFindSnapMoveSnapsAndMerges(t *testing.T) {
	p1 := newTestPiece(1, 1, 50, common.HeaderHeight+50, [4]piece.PieceId{0, 2, 0, 0})
	p2 := newTestPiece(2, 2, 320, common.HeaderHeight+240, [4]piece.PieceId{0, 0, 0, 1})

	g1 := piece.NewPieceGroup(1, p1)
	g2 := piece.NewPieceGroup(2, p2)
	puz := NewPuzzle([]*piece.Piece{p1, p2}, []*piece.PieceGroup{g1, g2}, 1, 2)

	sx, sy, tx, ty, ok := puz.FindSnapMove()
	if !ok {
		t.Fatal("expected FindSnapMove to succeed")
	}

	// Simulate drag from (sx, sy) to (tx, ty) without relying on hitMask by setting activeGroup directly.
	puz.activeGroup = p2.GroupId
	g2.BeginDrag(sx, sy)
	puz.MoveDraggedPiece(tx, ty)
	puz.HandleDraggedPieceSnapping(tx, ty)

	if puz.GroupCount() != 1 || !puz.IsSolved() {
		t.Fatalf("expected pieces to snap into 1 solved group, got GroupCount=%d", puz.GroupCount())
	}
}

func TestPinFirstPieceTopLeft(t *testing.T) {
	p1 := newTestPiece(1, 1, 900, 600, [4]piece.PieceId{0, 2, 0, 0})
	p2 := newTestPiece(2, 2, 200, 200, [4]piece.PieceId{0, 0, 0, 1})
	g1 := piece.NewPieceGroup(1, p1)
	g2 := piece.NewPieceGroup(2, p2)
	// Put g2 first to verify PinFirstPieceTopLeft moves g1 to index 0.
	puz := NewPuzzle([]*piece.Piece{p1, p2}, []*piece.PieceGroup{g2, g1}, 1, 2)

	puz.PinFirstPieceTopLeft()
	if p1.Pos.X != 80 || p1.Pos.Y != common.HeaderHeight+30 {
		t.Fatalf("expected p1 pinned to (80, %d), got %v", common.HeaderHeight+30, p1.Pos)
	}
	if puz.groupSlice[0].Id != g1.Id {
		t.Fatalf("expected g1 at groupSlice[0], got %d", puz.groupSlice[0].Id)
	}
}
