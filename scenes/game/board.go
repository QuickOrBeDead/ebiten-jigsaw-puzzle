package game

import (
	"image/color"
	"math"
	"time"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/common"
	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/piece"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// StepAutoPlay simulates dragging and dropping a piece for deterministic perf testing.
func (g *GameScene) StepAutoPlay(tick int) {
	if g.isPuzzleCompleted || g.puzzle == nil {
		return
	}
	phase := tick % 90
	cx, cy, ok := g.puzzle.FirstPieceCenter()
	if !ok {
		return
	}
	now := time.Now()
	switch {
	case phase == 0:
		if g.puzzle.SetPieceBeingDragged(cx, cy) {
			g.frame.MarkDirty()
		}
		g.updatePowerMode(now, cx, cy, true)
	case phase > 0 && phase < 45:
		angle := float64(phase) * 0.14
		tx := cx + int(math.Cos(angle)*6)
		ty := cy + int(math.Sin(angle)*6)
		if g.puzzle.MoveDraggedPiece(tx, ty) {
			g.frame.MarkDirty()
		}
		g.updatePowerMode(now, tx, ty, true)
	case phase == 45:
		if g.handlePieceDrop(cx, cy) {
			g.frame.MarkDirty()
		}
		g.updatePowerMode(now, cx, cy, true)
	}
}

func (g *GameScene) updateBoard(mx, my int) bool {
	hasInput := false

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		if g.puzzle.SetPieceBeingDragged(mx, my) {
			hasInput = true
			g.frame.MarkDirty()
		}
	}

	if inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft) {
		if g.handlePieceDrop(mx, my) {
			hasInput = true
			g.frame.MarkDirty()
		}
	}

	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) && (mx != g.lastMouseX || my != g.lastMouseY) {
		if g.puzzle.MoveDraggedPiece(mx, my) {
			hasInput = true
			g.frame.MarkDirty()
		}
	}

	return hasInput
}

func (g *GameScene) handlePieceDrop(mx, my int) bool {
	groupsBefore := g.puzzle.GroupCount()
	g.puzzle.HandleDraggedPieceSnapping(mx, my)
	if !g.puzzle.DropPuzzlePieces() {
		return false
	}

	g.incrementMoves()
	if g.puzzle.GroupCount() < groupsBefore {
		g.incrementScore()
		g.incrementCombo()
		g.onProgress.Emit(g.puzzle.GetCompletePercentage())
		if common.AudioManager != nil {
			common.AudioManager.PlaySnap()
		}
		return true
	}

	g.resetCombo()
	if common.AudioManager != nil {
		common.AudioManager.PlayDrop()
	}
	return true
}

func (g *GameScene) drawBoard(dst *ebiten.Image) {
	if g.ghostAlpha > 0.005 {
		opt := &ebiten.DrawImageOptions{}
		opt.ColorScale.Scale(1, 1, 1, float32(g.ghostAlpha))
		opt.GeoM.Translate(
			(float64(common.ScreenWidth)-float64(g.puzzleImage.Bounds().Dx()))/2,
			(float64(common.ScreenHeight)-float64(g.puzzleImage.Bounds().Dy()))/2,
		)
		dst.DrawImage(g.puzzleImage, opt)
	}

	g.puzzle.Draw(dst)

	if !g.hintUntil.IsZero() {
		now := time.Now()
		if now.Before(g.hintUntil) {
			pulse := 0.5 + 0.5*math.Sin(float64(now.UnixMilli())/160.0)
			g.drawHintHighlight(dst, g.hintPair[0], pulse)
			g.drawHintHighlight(dst, g.hintPair[1], pulse)
		}
	}
}

func (g *GameScene) drawHintHighlight(dst *ebiten.Image, p *piece.Piece, pulse float64) {
	if p == nil {
		return
	}
	x := float32(p.Pos.X) - 3
	y := float32(p.Pos.Y) - 3
	w := float32(p.Geo.BoxSize.W) + 6
	h := float32(p.Geo.BoxSize.H) + 6

	glowA := uint8(70 + 110*pulse)
	glowColor := color.RGBA{
		R: uint8(255 * float64(glowA) / 255),
		G: uint8(212 * float64(glowA) / 255),
		B: uint8(71 * float64(glowA) / 255),
		A: glowA,
	}
	common.DrawRoundedPanel(dst, x-3, y-3, w+6, h+6, 10, color.RGBA{}, 4, glowColor, true)
	common.DrawRoundedPanel(dst, x, y, w, h, 8, color.RGBA{}, 2.5, common.TableGoldLit, true)
}
