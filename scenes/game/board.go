package game

import (
	"image"
	"image/color"
	"math"
	"time"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/common"
	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/piece"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// StepAutoPlay simulates dragging and snapping neighboring pieces for deterministic perf testing.
func (g *GameScene) StepAutoPlay(tick int) {
	g.stepAutoPlay(tick, 90, 45)
}

// StepAutoPlayFast snaps pieces at a steady cadence (~2.3 snaps/sec) so perf tests sample ~25s of snapping before completion.
func (g *GameScene) StepAutoPlayFast(tick int) {
	g.stepAutoPlay(tick, 26, 13)
}

func (g *GameScene) stepAutoPlay(tick, period, dropPhase int) {
	if g.isPuzzleCompleted || g.puzzle == nil {
		return
	}
	if !g.autoPlayPinned {
		g.puzzle.PinFirstPieceTopLeft()
		g.autoPlayPinned = true
		g.boardRedraw = true
	}
	phase := tick % period
	now := time.Now()
	switch {
	case phase == 0:
		sx, sy, tx, ty, ok := g.puzzle.FindSnapMove()
		if !ok {
			g.autoPlayActive = false
			return
		}
		g.autoPlayStartX, g.autoPlayStartY = sx, sy
		g.autoPlayTargetX, g.autoPlayTargetY = tx, ty
		if g.puzzle.SetPieceBeingDragged(sx, sy) {
			g.autoPlayActive = true
			g.boardRedraw = true
		} else {
			g.autoPlayActive = false
		}
		g.power.Update(now, sx, sy, true)
	case phase > 0 && phase < dropPhase && g.autoPlayActive:
		t := float64(phase) / float64(dropPhase-1)
		mx := g.autoPlayStartX + int(float64(g.autoPlayTargetX-g.autoPlayStartX)*t)
		my := g.autoPlayStartY + int(float64(g.autoPlayTargetY-g.autoPlayStartY)*t)
		if g.puzzle.MoveDraggedPiece(mx, my) {
			g.boardRedraw = true
		}
		g.power.Update(now, mx, my, true)
	case phase == dropPhase && g.autoPlayActive:
		g.autoPlayActive = false
		if g.handlePieceDrop(g.autoPlayTargetX, g.autoPlayTargetY) {
			g.boardRedraw = true
		}
		g.power.Update(now, g.autoPlayTargetX, g.autoPlayTargetY, true)
	}
}

func (g *GameScene) updateBoard(mx, my int, uiActive bool) bool {
	if g.puzzle == nil {
		return false
	}
	hasInput := false

	if !uiActive && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		if g.puzzle.SetPieceBeingDragged(mx, my) {
			hasInput = true
			g.boardRedraw = true
		}
	}

	if !g.autoPlayActive && !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		if g.handlePieceDrop(mx, my) {
			hasInput = true
			g.boardRedraw = true
		}
	}

	lx, ly := g.power.LastMousePos()
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) && (mx != lx || my != ly) {
		if g.puzzle.MoveDraggedPiece(mx, my) {
			hasInput = true
			g.boardRedraw = true
		}
	}

	return hasInput
}

func (g *GameScene) handlePieceDrop(mx, my int) bool {
	if g.puzzle == nil {
		return false
	}
	groupsBefore := g.puzzle.GroupCount()
	g.puzzle.HandleDraggedPieceSnapping(mx, my)
	if !g.puzzle.DropPuzzlePieces() {
		return false
	}

	g.incrementMoves()
	merges := groupsBefore - g.puzzle.GroupCount()
	if merges > 0 {
		starsBefore := g.hud.Stars()
		g.incrementScore(merges)
		starsAfter := g.hud.Stars()
		if starsAfter > starsBefore {
			g.spawnFlyingStars(mx, my, starsBefore, starsAfter)
		}
		g.incrementCombo(merges)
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
	if g.ghostAlpha > 0.005 && g.puzzleImage != nil {
		opt := &ebiten.DrawImageOptions{}
		opt.ColorScale.Scale(1, 1, 1, float32(g.ghostAlpha))
		opt.GeoM.Translate(
			(float64(common.ScreenWidth)-float64(g.puzzleImage.Bounds().Dx()))/2,
			(float64(common.ScreenHeight)-float64(g.puzzleImage.Bounds().Dy()))/2,
		)
		dst.DrawImage(g.puzzleImage, opt)
	}

	if g.puzzle != nil {
		g.puzzle.DrawStatic(dst)
	}
}

func (g *GameScene) drawHintOverlay(dst *ebiten.Image) {
	if g.hintUntil.IsZero() {
		return
	}
	now := time.Now()
	if now.Before(g.hintUntil) {
		pulse := 0.5 + 0.5*math.Sin(float64(now.UnixMilli())/160.0)
		g.drawHintHighlight(dst, g.hintPair[0], pulse)
		g.drawHintHighlight(dst, g.hintPair[1], pulse)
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

type flyingStar struct {
	starIdx  int
	startX   float64
	startY   float64
	ctrlX    float64
	ctrlY    float64
	endX     float64
	endY     float64
	popTween common.Tween
	flyTween common.Tween
	landed   bool
}

func (g *GameScene) spawnFlyingStars(mx, my, starsBefore, starsAfter int) {
	for i := starsBefore; i < starsAfter && i < 3; i++ {
		g.hud.DeferStarPop(i)
		endX, endY := g.hud.StarScreenPos(i)
		startX, startY := float64(mx), float64(my)
		ctrlX := (startX + endX) * 0.5
		if math.Abs(endX-startX) < 90 {
			ctrlX = startX + 90
		}
		ctrlY := min(startY, endY) - 70
		delay := float64(i-starsBefore) * 0.09

		fs := flyingStar{
			starIdx: i,
			startX:  startX,
			startY:  startY,
			ctrlX:   ctrlX,
			ctrlY:   ctrlY,
			endX:    endX,
			endY:    endY,
		}
		fs.popTween.StartDelayed(0, 2.5, 0.25, delay, common.EaseOutBack)
		fs.flyTween.StartDelayed(0, 1, 1, delay+0.25, common.EaseInOutQuad)
		g.flyingStars = append(g.flyingStars, fs)
	}
}

func (g *GameScene) updateFlyingStars(dt float64) bool {
	if len(g.flyingStars) == 0 {
		return false
	}
	w := 0
	for i := range g.flyingStars {
		fs := &g.flyingStars[i]
		fs.popTween.Update(dt)
		stillFlying := fs.flyTween.Update(dt)
		if !stillFlying && !fs.landed {
			fs.landed = true
			g.hud.TriggerStarPop(fs.starIdx)
			if common.AudioManager != nil {
				common.AudioManager.PlayStar()
			}
			continue
		}
		if !fs.landed {
			g.flyingStars[w] = *fs
			w++
		}
	}
	g.flyingStars = g.flyingStars[:w]
	return true
}

func (g *GameScene) drawFlyingStars(dst *ebiten.Image) image.Rectangle {
	var dirty image.Rectangle
	if len(g.flyingStars) == 0 {
		return dirty
	}
	if g.flyingStarImg == nil {
		g.flyingStarImg = ebiten.NewImage(64, 64)
		common.DrawStar(g.flyingStarImg, 32, 32, 20, 9, hudGoldLit, 2.5, hudGoldBorder)
	}
	var op ebiten.DrawImageOptions
	op.Filter = ebiten.FilterLinear
	for i := range g.flyingStars {
		fs := &g.flyingStars[i]
		t := fs.flyTween.Value()
		inv := 1 - t
		x := inv*inv*fs.startX + 2*inv*t*fs.ctrlX + t*t*fs.endX
		y := inv*inv*fs.startY + 2*inv*t*fs.ctrlY + t*t*fs.endY

		var scale float64
		if fs.flyTween.Progress() > 0 {
			scale = 1.35 - 0.80*t
		} else {
			scale = max(0, fs.popTween.Value())
		}
		if scale <= 0.02 {
			continue
		}
		op.GeoM.Reset()
		op.GeoM.Translate(-32, -32)
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(x, y)
		dst.DrawImage(g.flyingStarImg, &op)
		pad := int(math.Ceil(20*scale)) + 5
		dirty = dirty.Union(image.Rect(int(x)-pad, int(y)-pad, int(x)+pad, int(y)+pad))
	}
	return dirty
}
