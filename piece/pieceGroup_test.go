package piece

import (
	"image"
	"image/color"
	"testing"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/common"
	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/edge"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestPieceGroupChangePositionLeftEdgeClamp(t *testing.T) {
	p := &Piece{
		Pos: image.Point{X: 10, Y: common.HeaderHeight + 20},
		Geo: &PieceGeometry{
			BoxSize:   common.Size{W: 120, H: 120},
			PieceSize: common.Size{W: 100, H: 100},
		},
		drawOpts: &ebiten.DrawImageOptions{},
	}
	g := &PieceGroup{
		Pieces:       []*Piece{p},
		x:            p.Pos.X,
		y:            p.Pos.Y,
		prevX:        50,
		prevY:        common.HeaderHeight + 50,
		boundsX:      0,
		boundsY:      0,
		boundsW:      120,
		boundsH:      120,
		pieceBoundsW: 100,
		pieceBoundsH: 100,
	}

	// Drag left past x=0 by 30 pixels (dx = -40, g.x = 10 -> clamped dx = -10).
	g.ChangePosition(10, common.HeaderHeight+50)

	if g.x != 0 {
		t.Fatalf("expected group x clamped to 0, got %d", g.x)
	}
	if p.Pos.X != 0 {
		t.Fatalf("expected piece Pos.X clamped to 0, got %d", p.Pos.X)
	}
	if g.prevX != 40 {
		t.Fatalf("expected prevX updated by clamped dx to 40, got %d", g.prevX)
	}

	// Also verify nonzero boundsX clamps g.x + boundsX to 0.
	p2 := &Piece{
		Pos: image.Point{X: 25, Y: common.HeaderHeight + 20},
		Geo: &PieceGeometry{
			BoxSize:   common.Size{W: 120, H: 120},
			PieceSize: common.Size{W: 100, H: 100},
		},
		drawOpts: &ebiten.DrawImageOptions{},
	}
	g2 := &PieceGroup{
		Pieces:       []*Piece{p2},
		x:            40,
		y:            p2.Pos.Y,
		prevX:        60,
		prevY:        common.HeaderHeight + 50,
		boundsX:      -15, // left edge of group is at 40 + (-15) = 25
		boundsY:      0,
		boundsW:      120,
		boundsH:      120,
		pieceBoundsW: 100,
		pieceBoundsH: 100,
	}

	g2.ChangePosition(10, common.HeaderHeight+50)

	if g2.x+g2.boundsX != 0 {
		t.Fatalf("expected group left edge (x+boundsX) clamped to 0, got %d (x=%d, boundsX=%d)", g2.x+g2.boundsX, g2.x, g2.boundsX)
	}
	if p2.Pos.X != 0 {
		t.Fatalf("expected piece Pos.X clamped to 0, got %d", p2.Pos.X)
	}
}

func TestPieceGroupContainsPureAndBeginDragSetsAnchor(t *testing.T) {
	mask := image.NewAlpha(image.Rect(0, 0, 20, 20))
	mask.SetAlpha(5, 5, color.Alpha{A: 255})

	p := &Piece{
		Pos:     image.Point{X: 10, Y: 10},
		hitMask: mask,
	}
	g := &PieceGroup{
		Pieces: []*Piece{p},
		prevX:  100,
		prevY:  200,
	}

	if !g.Contains(15, 15) {
		t.Fatalf("expected Contains(15, 15) to be true")
	}
	if g.prevX != 100 || g.prevY != 200 {
		t.Fatalf("expected Contains not to mutate prevX/prevY, got (%d, %d)", g.prevX, g.prevY)
	}

	g.BeginDrag(15, 15)
	if g.prevX != 15 || g.prevY != 15 {
		t.Fatalf("expected BeginDrag(15, 15) to set prevX/prevY to (15, 15), got (%d, %d)", g.prevX, g.prevY)
	}
}

func TestPieceGroupChangePositionClampsRightTopBottom(t *testing.T) {
	p := &Piece{
		Pos: image.Point{X: common.ScreenWidth - 110, Y: common.HeaderHeight + 10},
		Geo: &PieceGeometry{
			BoxSize:   common.Size{W: 100, H: 100},
			PieceSize: common.Size{W: 100, H: 100},
		},
		drawOpts: &ebiten.DrawImageOptions{},
	}
	g := &PieceGroup{
		Pieces:       []*Piece{p},
		x:            p.Pos.X,
		y:            p.Pos.Y,
		prevX:        p.Pos.X,
		prevY:        p.Pos.Y,
		boundsW:      100,
		boundsH:      100,
		pieceBoundsW: 100,
		pieceBoundsH: 100,
	}

	// Drag past right and top bounds.
	g.ChangePosition(g.prevX+50, g.prevY-50)
	if g.x+g.pieceBoundsW != common.ScreenWidth {
		t.Fatalf("expected right edge clamped to %d, got %d", common.ScreenWidth, g.x+g.pieceBoundsW)
	}
	if g.y != common.HeaderHeight {
		t.Fatalf("expected top edge clamped to %d, got %d", common.HeaderHeight, g.y)
	}

	// Drag past bottom bound.
	g.ChangePosition(g.prevX, g.prevY+common.ScreenHeight)
	wantBottom := common.ScreenHeight - common.FooterHeight
	if g.y+g.pieceBoundsH != wantBottom {
		t.Fatalf("expected bottom edge clamped to %d, got %d", wantBottom, g.y+g.pieceBoundsH)
	}
}

func TestPieceGroupCheckPieceMerge(t *testing.T) {
	geo := &PieceGeometry{
		Size:      common.Size{W: 100, H: 100},
		BoxSize:   common.Size{W: 100, H: 100},
		PieceSize: common.Size{W: 100, H: 100},
	}

	p1 := &Piece{
		Id:        1,
		GroupId:   1,
		Pos:       image.Point{X: 103, Y: 97}, // within 5px of (100, 100) right of p2
		Geo:       geo,
		Neighbors: [4]PieceId{0, 0, 0, 2},
	}
	p2 := &Piece{
		Id:        2,
		GroupId:   2,
		Pos:       image.Point{X: 0, Y: 100},
		Geo:       geo,
		Neighbors: [4]PieceId{0, 1, 0, 0},
	}
	p3 := &Piece{
		Id:        3,
		GroupId:   3,
		Pos:       image.Point{X: 0, Y: 250}, // too far
		Geo:       geo,
		Neighbors: [4]PieceId{2, 0, 0, 0},
	}
	p2.Neighbors[edge.Bottom] = 3

	pieceMap := map[PieceId]*Piece{1: p1, 2: p2, 3: p3}
	g1 := &PieceGroup{Id: 1, Pieces: []*Piece{p1}}

	gid, dx, dy := g1.CheckPieceMerge(pieceMap)
	if gid != 2 || dx != 3 || dy != -3 {
		t.Fatalf("expected merge with group 2 (dx=3, dy=-3), got gid=%d dx=%d dy=%d", gid, dx, dy)
	}

	// Out of threshold returns 0.
	p1.Pos = image.Point{X: 110, Y: 100}
	if gid, _, _ := g1.CheckPieceMerge(pieceMap); gid != 0 {
		t.Fatalf("expected no merge outside threshold, got gid=%d", gid)
	}

	// Same group neighbor clears neighbor link.
	p2.GroupId = 1
	p1.Pos = image.Point{X: 100, Y: 100}
	if gid, _, _ := g1.CheckPieceMerge(pieceMap); gid != 0 {
		t.Fatalf("expected no merge for same group, got gid=%d", gid)
	}
	if p1.GetNeighbor(edge.Left) != 0 || p2.GetNeighbor(edge.Right) != 0 {
		t.Fatalf("expected same-group neighbor link cleared, got p1=%v p2=%v", p1.Neighbors, p2.Neighbors)
	}
}

func TestPieceGroupContainsAABBEarlyOut(t *testing.T) {
	// Piece without hitMask: if AABB early-out works, out-of-bounds queries return false
	// without dereferencing p.hitMask.
	p := &Piece{
		Pos: image.Point{X: 100, Y: 100},
		Geo: &PieceGeometry{
			BoxSize:   common.Size{W: 50, H: 50},
			PieceSize: common.Size{W: 50, H: 50},
		},
	}
	g := &PieceGroup{
		Pieces:  []*Piece{p},
		x:       100,
		y:       100,
		boundsX: 0,
		boundsY: 0,
		boundsW: 50,
		boundsH: 50,
	}

	if g.Contains(50, 120) || g.Contains(150, 120) || g.Contains(120, 99) || g.Contains(120, 150) {
		t.Fatal("expected out-of-AABB coordinates to return false via early-out")
	}
}
