package game

import (
	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/common"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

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
	if g.showGhost {
		opt := &ebiten.DrawImageOptions{}
		opt.ColorScale.Scale(1, 1, 1, 0.35)
		opt.GeoM.Translate(
			(float64(common.ScreenWidth)-float64(g.puzzleImage.Bounds().Dx()))/2,
			(float64(common.ScreenHeight)-float64(g.puzzleImage.Bounds().Dy()))/2,
		)
		dst.DrawImage(g.puzzleImage, opt)
	}

	g.puzzle.Draw(dst)
}
