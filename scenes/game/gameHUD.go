package game

import (
	"image"
	"image/color"
	"math"
	"strconv"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/common"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/tinne26/etxt"
)

const (
	hudW, hudH = 490, 108
	hudX       = (common.ScreenWidth - hudW) / 2
	hudY       = 10

	mainBarCenterY = 27
	wellY          = 12
	wellH          = 30
	wellPadX       = 12
	wellLabelPadX  = 13

	timeX, timeW   = 30, 140
	scoreX, scoreW = 186, 150
	comboX, comboW = 352, 100

	progressTrayW     = 360
	progressTrayH     = 55
	progressTrayX     = (hudW - progressTrayW) / 2
	progressTrayY     = 50
	progressBarH      = 12
	progressTrackW    = progressTrayW - 24
	progressTrackX    = (hudW - progressTrackW) / 2
	progressTrackY    = progressTrayY + 10
	progressFillInset = 1
	progressFillMaxW  = progressTrackW - 2*progressFillInset
	progressFillH     = progressBarH - 2*progressFillInset
)

var (
	hudGoldTop        = color.RGBA{R: 246, G: 195, B: 88, A: 255}  // #F6C358
	hudGoldBottom     = color.RGBA{R: 186, G: 116, B: 26, A: 255}  // #BA741A
	hudGoldFill       = color.RGBA{R: 217, G: 146, B: 43, A: 255}  // #D9922B
	hudGoldBorder     = color.RGBA{R: 122, G: 72, B: 16, A: 255}   // #7A4810
	hudGoldLit        = color.RGBA{R: 255, G: 212, B: 71, A: 255}  // #FFD447
	hudWellTop        = color.RGBA{R: 36, G: 26, B: 21, A: 255}    // #241A15
	hudWellBottom     = color.RGBA{R: 59, G: 43, B: 35, A: 255}    // #3B2B23
	hudWellFill       = color.RGBA{R: 45, G: 33, B: 27, A: 255}    // #2D211B
	hudWellLabelColor = color.RGBA{R: 217, G: 182, B: 132, A: 255} // #D9B684 - Muted warm gold ("TIME", "SCORE", "COMBO")
	hudWellValueColor = color.RGBA{R: 255, G: 248, B: 236, A: 255} // #FFF8EC
	hudFillTop        = color.RGBA{R: 76, G: 217, B: 100, A: 255}  // #4CD964
	hudFillBot        = color.RGBA{R: 36, G: 138, B: 61, A: 255}   // #248A3D
)

var hudTextBgRect = image.Rect(hudX, hudY, hudX+hudW, hudY+progressTrayY)
var hudProgressBgRect = image.Rect(hudX, hudY+progressTrayY, hudX+hudW, hudY+hudH)

type hudRegion struct {
	layer  *common.CachedLayer
	bgRect image.Rectangle
	render func(*ebiten.Image)
}

func (r hudRegion) Bounds() image.Rectangle          { return r.bgRect }
func (r hudRegion) Update(*common.SceneContext) bool { return false }
func (r hudRegion) IsDirty() bool                    { return r.layer.IsDirty() }
func (r hudRegion) Draw(dst *ebiten.Image)           { r.layer.Draw(dst, r.render) }

type GameHUD struct {
	text     common.CachedLayer
	progress common.CachedLayer
	textR    *common.TextRenderer

	elapsed    string
	score      int32
	combo      int32
	pct        int
	pieceCount int
	stars      int

	displayScore  float64
	scoreTween    common.Tween
	comboTween    common.Tween
	starTweens    [3]common.Tween
	deferredStars [3]bool
	litStarImg    *ebiten.Image
	dimStarImg    *ebiten.Image
}

func newGameHUD(textR *common.TextRenderer) GameHUD {
	return GameHUD{
		text:     common.NewCachedLayer(hudX, hudY, hudW, progressTrayY),
		progress: common.NewCachedLayer(hudX, hudY+progressTrayY, hudW, hudH-progressTrayY),
		textR:    textR,
		combo:    1,
	}
}

func (h *GameHUD) SetPieceCount(pieceCount int) {
	if h.pieceCount == pieceCount {
		return
	}
	h.pieceCount = pieceCount
	h.progress.MarkDirty()
	h.updateStars()
}

func (h *GameHUD) SetScore(score int32) {
	if h.score == score {
		return
	}
	h.score = score
	if score == 0 {
		h.displayScore = 0
		h.scoreTween.Stop()
	} else {
		h.scoreTween.Start(h.displayScore, float64(score), 0.28, common.EaseOutCubic)
	}
	h.text.MarkDirty()
	h.progress.MarkDirty()
	h.updateStars()
}

func (h *GameHUD) SetCombo(combo int32) {
	if h.combo == combo {
		return
	}
	if combo > h.combo && combo > 1 {
		h.comboTween.Start(0, 1, 0.22, common.EaseOutCubic)
	}
	h.combo = combo
	h.text.MarkDirty()
}

func (h *GameHUD) SetElapsed(elapsed string) {
	if h.elapsed == elapsed {
		return
	}
	h.elapsed = elapsed
	h.text.MarkDirty()
}

func (h *GameHUD) SetProgress(pct int) {
	pct = max(0, min(100, pct))
	if h.pct == pct {
		return
	}
	h.pct = pct
	h.progress.MarkDirty()
	h.updateStars()
}

func (h *GameHUD) updateStars() {
	oneStar := int32(h.pieceCount) * 50
	twoStar, threeStar := starThresholds(h.pieceCount)
	stars := 0
	if h.score >= threeStar {
		stars = 3
	} else if h.score >= twoStar {
		stars = 2
	} else if (h.pieceCount > 0 && h.score >= oneStar) || h.pct >= 100 {
		stars = 1
	}
	if stars != h.stars {
		if stars > h.stars {
			for i := h.stars; i < stars && i < len(h.starTweens); i++ {
				h.starTweens[i].Start(0, 1, 0.36, common.EaseOutCubic)
			}
		} else if stars == 0 {
			for i := range h.starTweens {
				h.starTweens[i].Stop()
				h.deferredStars[i] = false
			}
		}
		h.stars = stars
		h.progress.MarkDirty()
	}
}

func (h *GameHUD) Stars() int {
	return h.stars
}

// DeferStarPop holds a newly earned star unlit until a flying star lands on it.
func (h *GameHUD) DeferStarPop(starIdx int) {
	if starIdx < 0 || starIdx >= len(h.starTweens) {
		return
	}
	h.starTweens[starIdx].Stop()
	h.deferredStars[starIdx] = true
	h.progress.MarkDirty()
}

// TriggerStarPop lights a deferred star and plays its bounce + halo animation.
func (h *GameHUD) TriggerStarPop(starIdx int) {
	if starIdx < 0 || starIdx >= len(h.starTweens) {
		return
	}
	h.deferredStars[starIdx] = false
	h.starTweens[starIdx].Start(0, 1, 0.36, common.EaseOutCubic)
	h.progress.MarkDirty()
}

// StarScreenPos returns the screen-space center of HUD star milestone starIdx (0..2).
func (h *GameHUD) StarScreenPos(starIdx int) (float64, float64) {
	positions := starBarPositions(h.pieceCount)
	if starIdx < 0 {
		starIdx = 0
	} else if starIdx >= len(positions) {
		starIdx = len(positions) - 1
	}
	const fillX = float64(progressTrackX + progressFillInset)
	const fillY = float64(progressTrackY - progressTrayY + progressFillInset)
	sx := float64(hudX) + fillX + float64(progressFillMaxW)*float64(positions[starIdx])
	sy := float64(hudY+progressTrayY) + fillY + 19
	return sx, sy
}

func (h *GameHUD) UpdateTweens(dt float64) bool {
	active := false
	if h.scoreTween.Active() {
		h.scoreTween.Update(dt)
		h.displayScore = h.scoreTween.Value()
		h.text.MarkDirty()
		h.progress.MarkDirty()
		if h.scoreTween.Active() {
			active = true
		}
	}
	if h.comboTween.Active() {
		h.comboTween.Update(dt)
		h.text.MarkDirty()
		if h.comboTween.Active() {
			active = true
		}
	}
	for i := range h.starTweens {
		if h.starTweens[i].Active() {
			h.starTweens[i].Update(dt)
			h.progress.MarkDirty()
			if h.starTweens[i].Active() {
				active = true
			}
		}
	}
	return active
}

func (h *GameHUD) AddToStage(stage *common.Stage) {
	stage.Add(hudRegion{layer: &h.text, bgRect: hudTextBgRect, render: h.renderText})
	stage.Add(hudRegion{layer: &h.progress, bgRect: hudProgressBgRect, render: h.renderProgress})
}

func (h *GameHUD) renderText(dst *ebiten.Image) {
	shownScore := int64(h.score)
	if h.scoreTween.Active() {
		shownScore = int64(math.Round(h.displayScore))
	}
	h.textR.SetAlign(etxt.Right)
	h.textR.SetSize(16)
	h.textR.SetColor(hudWellValueColor)
	h.textR.Draw(dst, h.elapsed, timeX+timeW-wellPadX, mainBarCenterY)
	h.textR.Draw(dst, strconv.FormatInt(shownScore, 10), scoreX+scoreW-wellPadX, mainBarCenterY)

	if h.comboTween.Active() {
		p := h.comboTween.Progress()
		h.textR.SetSize(16 + 4*math.Sin(p*math.Pi))
		h.textR.SetColor(hudGoldLit)
	} else {
		h.textR.SetColor(hudGoldTop)
	}
	h.textR.Draw(dst, "x"+strconv.FormatInt(int64(h.combo), 10), comboX+comboW-wellPadX, mainBarCenterY)
	h.textR.SetSize(16)
}

func starBarPositions(pieceCount int) [3]float32 {
	if pieceCount <= 0 {
		return [3]float32{0.15, 0.50, 1.0}
	}
	oneStar := float32(pieceCount) * 50
	twoStar, threeStar := starThresholds(pieceCount)
	maxScore := float32(threeStar)
	return [3]float32{
		min(1.0, oneStar/maxScore),
		min(1.0, float32(twoStar)/maxScore),
		1.0,
	}
}

func (h *GameHUD) renderProgress(dst *ebiten.Image) {
	const fillX float32 = progressTrackX + progressFillInset
	const fillY float32 = progressTrackY - progressTrayY + progressFillInset

	_, threeStar := starThresholds(h.pieceCount)
	barScore := float32(h.score)
	if h.scoreTween.Active() {
		barScore = float32(h.displayScore)
	}
	ratio := float32(0)
	if threeStar > 0 {
		ratio = min(1.0, max(0, barScore/float32(threeStar)))
	}
	fillW := float32(progressFillMaxW) * ratio
	if fillW > 0 {
		radius := min(float32(4), fillW/2)
		common.DrawGradientRoundedPanel(dst, fillX, fillY, fillW, progressFillH, radius, hudFillTop, hudFillBot, 0, nil, false)
	}

	positions := starBarPositions(h.pieceCount)
	for i, pos := range positions {
		sx := fillX + float32(progressFillMaxW)*pos
		sy := fillY + 19
		vector.FillRect(dst, sx-1, fillY+5, 2, 7, hudGoldFill, false)
		lit := h.stars >= i+1 && !h.deferredStars[i]
		scale := float32(1.0)
		if h.starTweens[i].Active() {
			p := h.starTweens[i].Progress()
			scale = float32(1.0 + 0.45*math.Sin(p*math.Pi))
			haloR := float32(10 + 14*common.EaseOutCubic(p))
			haloA := uint8(200 * (1 - p))
			if haloA > 0 {
				haloClr := color.RGBA{
					R: haloA,
					G: uint8(212 * float64(haloA) / 255),
					B: uint8(71 * float64(haloA) / 255),
					A: haloA,
				}
				vector.StrokeCircle(dst, sx, sy, haloR, 2, haloClr, true)
			}
		}
		starImg := h.starSprite(lit)
		var op ebiten.DrawImageOptions
		op.Filter = ebiten.FilterLinear
		op.GeoM.Translate(-16, -16)
		op.GeoM.Scale(float64(scale), float64(scale))
		op.GeoM.Translate(float64(sx), float64(sy))
		dst.DrawImage(starImg, &op)
	}
}

func (h *GameHUD) starSprite(lit bool) *ebiten.Image {
	if lit {
		if h.litStarImg == nil {
			h.litStarImg = ebiten.NewImage(32, 32)
			common.DrawStar(h.litStarImg, 16, 16, 10, 4.5, hudGoldLit, 1.5, hudGoldFill)
		}
		return h.litStarImg
	}
	if h.dimStarImg == nil {
		h.dimStarImg = ebiten.NewImage(32, 32)
		common.DrawStar(h.dimStarImg, 16, 16, 10, 4.5, hudWellFill, 1.5, hudGoldFill)
	}
	return h.dimStarImg
}

func buildHUDFrameCache(text *common.TextRenderer) *ebiten.Image {
	img := ebiten.NewImage(hudW, hudH)

	// 1. Hanging progress tray
	common.DrawGradientRoundedPanel(img, progressTrayX, progressTrayY, progressTrayW, progressTrayH, 10, hudGoldFill, hudGoldBottom, 1.5, hudGoldBorder, true)

	// Progress bar track (star milestones are rendered dynamically per piece count)
	common.DrawGradientRoundedPanel(img, progressTrackX, progressTrackY, progressTrackW, progressBarH, 8, hudWellTop, hudWellBottom, 1, hudGoldBorder, false)

	// 2. Main bar + 3 dark inset wells
	common.DrawGradientRoundedPanel(img, 15, 2, 460, 50, 23, hudGoldTop, hudGoldBottom, 1.5, hudGoldBorder, true)
	common.DrawGradientRoundedPanel(img, timeX, wellY, timeW, wellH, 16, hudWellTop, hudWellBottom, 1.5, hudGoldBorder, false)    // Time
	common.DrawGradientRoundedPanel(img, scoreX, wellY, scoreW, wellH, 16, hudWellTop, hudWellBottom, 1.5, hudGoldBorder, false) // Score
	common.DrawGradientRoundedPanel(img, comboX, wellY, comboW, wellH, 16, hudWellTop, hudWellBottom, 1.5, hudGoldBorder, false) // Combo

	text.SetColor(hudWellLabelColor)
	text.SetSize(14)
	text.SetAlign(etxt.Left)

	text.Draw(img, "TIME", timeX+wellLabelPadX, mainBarCenterY)
	text.Draw(img, "SCORE", scoreX+wellLabelPadX, mainBarCenterY)
	text.Draw(img, "COMBO", comboX+wellLabelPadX, mainBarCenterY)

	text.SetColor(hudWellFill)
	text.SetSize(22)
	text.SetAlign(etxt.Left)
	text.Draw(img, "•", timeX+timeW+4, mainBarCenterY)
	text.Draw(img, "•", scoreX+scoreW+4, mainBarCenterY)

	// Left & right circular jigsaw tabs
	tabLeft := &vector.Path{}
	tabLeft.Arc(18, mainBarCenterY, 5, 0, 2*math.Pi, vector.Clockwise)
	common.FillPathWithColor(img, tabLeft, 0, 0, hudGoldFill, true)
	common.StrokePathWithColor(img, tabLeft, 0, 0, 2, hudGoldBorder, true)

	tabRight := &vector.Path{}
	tabRight.Arc(hudW-18, mainBarCenterY, 5, 0, 2*math.Pi, vector.Clockwise)
	common.FillPathWithColor(img, tabRight, 0, 0, hudGoldFill, true)
	common.StrokePathWithColor(img, tabRight, 0, 0, 2, hudGoldBorder, true)

	return img
}
