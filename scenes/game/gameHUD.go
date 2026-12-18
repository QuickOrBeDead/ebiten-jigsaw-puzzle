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

	progressTrayW     = 340
	progressTrayH     = 55
	progressTrayX     = (hudW - progressTrayW) / 2
	progressTrayY     = 50
	progressBarH      = 12
	progressTrackW    = progressTrayW - 10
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

var hudStarThresholds = [3]int{25, 60, 95}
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
	h.updateStars()
}

func (h *GameHUD) SetScore(score int32) {
	if h.score == score {
		return
	}
	h.score = score
	h.text.MarkDirty()
	h.updateStars()
}

func (h *GameHUD) SetCombo(combo int32) {
	if h.combo == combo {
		return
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
	twoStar, threeStar := starThresholds(h.pieceCount)
	stars := 0
	if h.score >= threeStar {
		stars = 3
	} else if h.score >= twoStar {
		stars = 2
	} else if h.pct >= 100 {
		stars = 1
	}
	if stars != h.stars {
		h.stars = stars
		h.progress.MarkDirty()
	}
}

func (h *GameHUD) AddToStage(stage *common.Stage) {
	stage.Add(hudRegion{layer: &h.text, bgRect: hudTextBgRect, render: h.renderText})
	stage.Add(hudRegion{layer: &h.progress, bgRect: hudProgressBgRect, render: h.renderProgress})
}

func (h *GameHUD) renderText(dst *ebiten.Image) {
	h.textR.SetAlign(etxt.Right)
	h.textR.SetSize(16)
	h.textR.SetColor(hudWellValueColor)
	h.textR.Draw(dst, h.elapsed, timeX+timeW-wellPadX, mainBarCenterY)
	h.textR.Draw(dst, strconv.FormatInt(int64(h.score), 10), scoreX+scoreW-wellPadX, mainBarCenterY)
	h.textR.SetColor(hudGoldTop)
	h.textR.Draw(dst, "x"+strconv.FormatInt(int64(h.combo), 10), comboX+comboW-wellPadX, mainBarCenterY)
}

func (h *GameHUD) renderProgress(dst *ebiten.Image) {
	const fillX float32 = progressTrackX + progressFillInset
	const fillY float32 = progressTrackY - progressTrayY + progressFillInset
	fillW := float32(progressFillMaxW) * float32(h.pct) / 100.0
	if fillW > 0 {
		radius := min(float32(4), fillW/2)
		common.DrawGradientRoundedPanel(dst, fillX, fillY, fillW, progressFillH, radius, hudFillTop, hudFillBot, 0, nil, false)
	}

	for i, threshold := range hudStarThresholds {
		if h.stars < i+1 {
			continue
		}
		sx := fillX + float32(progressFillMaxW)*float32(threshold)/100.0
		sy := fillY + 19
		common.DrawStar(dst, sx, sy, 10, 4.5, hudGoldLit, 1.5, hudGoldFill)
	}
}

func buildHUDFrameCache(text *common.TextRenderer) *ebiten.Image {
	img := ebiten.NewImage(hudW, hudH)

	// 1. Hanging progress tray
	common.DrawGradientRoundedPanel(img, progressTrayX, progressTrayY, progressTrayW, progressTrayH, 10, hudGoldFill, hudGoldBottom, 1.5, hudGoldBorder, true)

	// Progress bar track + unlit star milestones & hangers
	common.DrawGradientRoundedPanel(img, progressTrackX, progressTrackY, progressTrackW, progressBarH, 8, hudWellTop, hudWellBottom, 1, hudGoldBorder, false)
	const localFillX float32 = progressTrackX + progressFillInset
	const localFillY float32 = progressTrackY + progressFillInset
	for _, threshold := range hudStarThresholds {
		sx := localFillX + float32(progressFillMaxW)*float32(threshold)/100.0
		sy := localFillY + 19
		vector.FillRect(img, sx-1, localFillY+5, 2, 7, hudGoldFill, false)
		common.DrawStar(img, sx, sy, 10, 4.5, hudWellFill, 1.5, hudGoldFill)
	}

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
