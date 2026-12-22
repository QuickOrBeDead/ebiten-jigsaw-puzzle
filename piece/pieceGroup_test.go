package piece

import (
	"image"
	"image/color"
	"testing"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/common"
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
