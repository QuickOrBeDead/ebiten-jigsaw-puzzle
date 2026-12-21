package game

import (
	"fmt"
	"image/color"
	"math"
	"path"
	"strconv"
	"strings"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/common"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/tinne26/etxt"
)

type nextPuzzleInfo struct {
	key        string
	name       string
	category   string
	img        *ebiten.Image
	pieceCount int
}

type scoreBreakdown struct {
	baseScore       int32
	comboBonus      int32
	completionBonus int32
	efficiencyPct   int
	efficiencyBonus int32
	noGhost         bool
	noHints         bool
	multiplier      float64
	multiplierBonus int32
	finalScore      int32
	stars           int
}

type completionAnim struct {
	backdropTween common.Tween
	cardSlide     common.Tween
	starTweens    [3]common.Tween
	scoreTween    common.Tween
}

func (g *GameScene) startCompletionTweens() {
	g.compAnim.backdropTween.Start(0, float64(compDimColor.A), 0.22, common.EaseOutCubic)
	g.compAnim.cardSlide.Start(28, 0, 0.30, common.EaseOutBack)
	for i := range g.compAnim.starTweens {
		g.compAnim.starTweens[i].StartDelayed(0, 1, 0.28, 0.14+float64(i)*0.14, common.EaseOutBack)
	}
	g.compAnim.scoreTween.StartDelayed(0, float64(g.scoreSummary.finalScore), 0.52, 0.12, common.EaseOutCubic)
}

func (g *GameScene) updateCompletionTweens(dt float64) bool {
	a := g.compAnim.backdropTween.Update(dt)
	b := g.compAnim.cardSlide.Update(dt)
	c := g.compAnim.scoreTween.Update(dt)
	s0 := g.compAnim.starTweens[0].Update(dt)
	s1 := g.compAnim.starTweens[1].Update(dt)
	s2 := g.compAnim.starTweens[2].Update(dt)
	return a || b || c || s0 || s1 || s2
}

const (
	compCardW   float32 = 680
	compCardH   float32 = 448
	compCardPad float32 = 22
	compCardX   float32 = (float32(common.ScreenWidth) - compCardW) / 2
	compCardY   float32 = (float32(common.ScreenHeight)-compCardH)/2 + 14
)

var (
	compDimColor      = color.RGBA{R: 20, G: 13, B: 9, A: 170}
	compSubtitleColor = color.RGBA{R: 92, G: 55, B: 12, A: 255}
	compBonusEarned   = color.RGBA{R: 76, G: 217, B: 100, A: 255}
	compBonusMuted    = color.RGBA{R: 150, G: 130, B: 108, A: 255}
	compDividerColor  = color.RGBA{R: 217, G: 182, B: 132, A: 64}
	compBreakdownBot  = color.RGBA{R: 50, G: 36, B: 29, A: 255}
)

func newCompletionButtons(buttonOptions []common.ButtonOptFunc) []*common.Button {
	galleryBtn := common.NewButton(
		common.ButtonTypeNormal, common.ButtonColorSecondary, common.ButtonSizeSmall,
		0, 0, "Gallery",
		append(buttonOptions, common.ButtonOption.WithFontSize(16))...,
	)
	replayBtn := common.NewButton(
		common.ButtonTypeNormal, common.ButtonColorSecondary, common.ButtonSizeSmall,
		0, 0, "Replay",
		append(buttonOptions, common.ButtonOption.WithFontSize(16))...,
	)
	nextBtn := common.NewButton(
		common.ButtonTypeNormal, common.ButtonColorPrimary, common.ButtonSizeNormal,
		0, 0, "Next Puzzle >",
		append(buttonOptions,
			common.ButtonOption.WithFontColor(color.White),
			common.ButtonOption.WithFontSize(16),
		)...,
	)

	const gap float32 = 16
	galleryW := float32(galleryBtn.Bounds().Dx())
	replayW := float32(replayBtn.Bounds().Dx())
	nextW := float32(nextBtn.Bounds().Dx())
	totalW := galleryW + gap + replayW + gap + nextW
	x := compCardX + (compCardW-totalW)/2
	btnRowY := compCardY + compCardH - compCardPad - float32(nextBtn.Bounds().Dy())

	galleryBtn.X = x
	galleryBtn.Y = btnRowY + float32(nextBtn.Bounds().Dy()-galleryBtn.Bounds().Dy())/2
	x += galleryW + gap

	replayBtn.X = x
	replayBtn.Y = btnRowY + float32(nextBtn.Bounds().Dy()-replayBtn.Bounds().Dy())/2
	x += replayW + gap

	nextBtn.X = x
	nextBtn.Y = btnRowY

	return []*common.Button{galleryBtn, replayBtn, nextBtn}
}

func (g *GameScene) loadNextPuzzle() {
	next, ok := common.FindNextPuzzle(g.gameImage.GetPuzzleKey())
	if !ok {
		g.nextPuzzle = nil
		if len(g.completionButtons) >= 3 {
			g.completionButtons[2].Label = "Back to Gallery"
		}
		return
	}
	img, err := common.Resources.LoadImage(path.Join("pictures", next.File))
	if err != nil {
		g.nextPuzzle = nil
		if len(g.completionButtons) >= 3 {
			g.completionButtons[2].Label = "Back to Gallery"
		}
		return
	}
	g.nextPuzzle = &nextPuzzleInfo{
		key:        next.File,
		name:       next.Name,
		category:   next.Category,
		img:        img,
		pieceCount: g.gameImage.GetPieceCount(),
	}
	if len(g.completionButtons) >= 3 {
		g.completionButtons[2].Label = "Next Puzzle >"
	}
}

func (g *GameScene) completionSlideOffset() float32 {
	if g.compAnim.cardSlide.Active() {
		return float32(g.compAnim.cardSlide.Value())
	}
	return 0
}

func (g *GameScene) updateCompletionButtons(context *common.SceneContext) bool {
	hasInput := false
	slideOffset := g.completionSlideOffset()
	for _, btn := range g.completionButtons {
		origY := btn.Y
		btn.Y += slideOffset
		changed := btn.Update(context)
		btn.Y = origY
		if changed {
			hasInput = true
			g.frame.MarkDirty()
		}
		if !btn.Clicked() {
			continue
		}
		hasInput = true
		g.frame.MarkDirty()
		switch btn.Label {
		case "Gallery", "Back to Gallery":
			context.SceneManager.SetScene("startGame")
		case "Replay":
			context.SceneManager.SetScene("game")
		case "Next Puzzle >":
			if g.nextPuzzle != nil {
				g.gameImage.SetPuzzleKey(g.nextPuzzle.key)
				g.gameImage.SetPieceCount(g.nextPuzzle.pieceCount)
				g.gameImage.SetImage(g.nextPuzzle.name, g.nextPuzzle.img)
				context.SceneManager.SetScene("game")
			} else {
				context.SceneManager.SetScene("startGame")
			}
		}
	}
	return hasInput
}

func (g *GameScene) drawCompletionBanner(screen *ebiten.Image) {
	// Dim backdrop
	dim := compDimColor
	if g.compAnim.backdropTween.Active() {
		dim.A = uint8(g.compAnim.backdropTween.Value())
	}
	vector.FillRect(screen, 0, 0, float32(common.ScreenWidth), float32(common.ScreenHeight), dim, false)

	slideOffset := g.completionSlideOffset()
	cardY := compCardY + slideOffset

	// Main gold card
	common.DrawGradientRoundedPanel(screen, compCardX, cardY, compCardW, compCardH, 22, hudGoldTop, hudGoldBottom, 2.5, hudGoldBorder, true)

	// Side rivets
	var rivet vector.Path
	for _, rx := range [2]float32{compCardX + 20, compCardX + compCardW - 20} {
		rivet.Reset()
		rivet.Arc(rx, cardY+26, 5, 0, 2*math.Pi, vector.Clockwise)
		common.FillPathWithColor(screen, &rivet, 0, 0, hudGoldFill, true)
		common.StrokePathWithColor(screen, &rivet, 0, 0, 2, hudGoldBorder, true)
	}

	// 3-star arch on top
	centerX := compCardX + compCardW/2
	s1Fill, s2Fill, s3Fill := hudWellFill, hudWellFill, hudWellFill
	if g.scoreSummary.stars >= 1 {
		s1Fill = hudGoldLit
	}
	if g.scoreSummary.stars >= 2 {
		s2Fill = hudGoldLit
	}
	if g.scoreSummary.stars >= 3 {
		s3Fill = hudGoldLit
	}
	s1Scale := float32(1.0)
	if g.compAnim.starTweens[0].Active() {
		s1Scale = float32(max(0, g.compAnim.starTweens[0].Value()))
	}
	s2Scale := float32(1.0)
	if g.compAnim.starTweens[1].Active() {
		s2Scale = float32(max(0, g.compAnim.starTweens[1].Value()))
	}
	s3Scale := float32(1.0)
	if g.compAnim.starTweens[2].Active() {
		s3Scale = float32(max(0, g.compAnim.starTweens[2].Value()))
	}
	if s1Scale > 0.02 {
		common.DrawStar(screen, centerX-54, cardY+2, 22*s1Scale, 10*s1Scale, s1Fill, 2.5, hudGoldBorder)
	}
	if s3Scale > 0.02 {
		common.DrawStar(screen, centerX+54, cardY+2, 22*s3Scale, 10*s3Scale, s3Fill, 2.5, hudGoldBorder)
	}
	if s2Scale > 0.02 {
		common.DrawStar(screen, centerX, cardY-10, 30*s2Scale, 13.5*s2Scale, s2Fill, 3, hudGoldBorder)
	}

	// Title & subtitle
	g.text.SetAlign(etxt.Center)
	g.text.SetColor(hudWellFill)
	g.text.SetSize(26)
	g.text.Draw(screen, "Puzzle Completed!", int(centerX), int(cardY+54))

	g.text.SetColor(compSubtitleColor)
	g.text.SetSize(13)
	g.text.Draw(screen, fmt.Sprintf("%s  •  %d Pieces", g.pictureName, g.puzzle.PieceCount), int(centerX), int(cardY+76))

	innerX := compCardX + compCardPad
	innerW := compCardW - 2*compCardPad
	const colGap float32 = 14
	const leftW float32 = 368
	rightW := innerW - leftW - colGap
	rightX := innerX + leftW + colGap
	s := g.scoreSummary

	shownFinalScore := s.finalScore
	if g.compAnim.scoreTween.Active() {
		shownFinalScore = int32(math.Round(g.compAnim.scoreTween.Value()))
	}

	// Left column: Final Score + Time/Moves hero well
	heroY := cardY + 90
	const heroH float32 = 72
	common.DrawGradientRoundedPanel(screen, innerX, heroY, leftW, heroH, 16, hudWellTop, hudWellBottom, 2, hudGoldBorder, false)
	g.text.SetAlign(etxt.Left)
	g.text.SetColor(hudWellLabelColor)
	g.text.SetSize(11)
	g.text.Draw(screen, "FINAL SCORE", int(innerX+16), int(heroY+20))
	g.text.SetColor(hudGoldLit)
	g.text.SetSize(32)
	g.text.Draw(screen, formatScore(shownFinalScore), int(innerX+16), int(heroY+48))

	g.text.SetAlign(etxt.Right)
	g.text.SetSize(12)
	g.text.SetColor(hudWellLabelColor)
	g.text.Draw(screen, "TIME   ", int(innerX+leftW-70), int(heroY+25))
	g.text.Draw(screen, "MOVES   ", int(innerX+leftW-70), int(heroY+49))
	g.text.SetSize(15)
	g.text.SetColor(hudWellValueColor)
	g.text.Draw(screen, g.getElapsedTime(), int(innerX+leftW-16), int(heroY+25))
	g.text.Draw(screen, strconv.Itoa(g.moves), int(innerX+leftW-16), int(heroY+49))

	// Left column: Score breakdown panel
	panelY := heroY + heroH + 10
	const panelH float32 = 190
	common.DrawGradientRoundedPanel(screen, innerX, panelY, leftW, panelH, 14, hudWellTop, compBreakdownBot, 1.5, hudGoldBorder, false)

	rowLeft := int(innerX + 16)
	rowRight := int(innerX + leftW - 16)
	g.text.SetAlign(etxt.Left)
	g.text.SetColor(hudWellLabelColor)
	g.text.SetSize(11)
	g.text.Draw(screen, "SCORE BREAKDOWN", rowLeft, int(panelY+18))
	vector.FillRect(screen, innerX+14, panelY+28, leftW-28, 1, compDividerColor, false)

	y := int(panelY + 46)
	drawBonusRow(g.text, screen, rowLeft, rowRight, y, fmt.Sprintf("Base Score (%d × 50)", g.puzzle.PieceCount), formatScore(s.baseScore), hudWellValueColor)
	y += 22
	drawBonusRow(g.text, screen, rowLeft, rowRight, y, "Combo Bonus", "+"+formatScore(s.comboBonus), compBonusEarned)
	y += 22
	drawBonusRow(g.text, screen, rowLeft, rowRight, y, fmt.Sprintf("Completion Bonus (%d × 25)", g.puzzle.PieceCount), "+"+formatScore(s.completionBonus), compBonusEarned)
	y += 22
	drawBonusRow(g.text, screen, rowLeft, rowRight, y, fmt.Sprintf("Efficiency Bonus (%d%%)", s.efficiencyPct), "+"+formatScore(s.efficiencyBonus), compBonusEarned)

	vector.FillRect(screen, innerX+14, float32(y+11), leftW-28, 1, compDividerColor, false)
	y += 24
	if s.noGhost {
		drawBonusRow(g.text, screen, rowLeft, rowRight, y, "No Ghost Bonus", "+5%", compBonusEarned)
	} else {
		drawBonusRow(g.text, screen, rowLeft, rowRight, y, "No Ghost Bonus (used)", "+0%", compBonusMuted)
	}
	y += 22
	if s.noHints {
		drawBonusRow(g.text, screen, rowLeft, rowRight, y, "No Hints Bonus", "+10%", compBonusEarned)
	} else {
		drawBonusRow(g.text, screen, rowLeft, rowRight, y, "No Hints Bonus (used)", "+0%", compBonusMuted)
	}

	if s.multiplierBonus > 0 {
		g.text.SetAlign(etxt.Center)
		g.text.SetSize(12)
		g.text.SetColor(hudGoldTop)
		g.text.Draw(screen, fmt.Sprintf("Total Multiplier: ×%.2f (+%s)", s.multiplier, formatScore(s.multiplierBonus)), int(innerX+leftW/2), int(panelY+panelH-12))
	}

	// Right column: Up Next preview card (or Collection Complete)
	const rightH float32 = 272
	common.DrawGradientRoundedPanel(screen, rightX, heroY, rightW, rightH, 16, hudWellTop, compBreakdownBot, 1.5, hudGoldBorder, false)
	g.drawNextPuzzleCard(screen, rightX, heroY, rightW, rightH)

	// Action buttons
	for _, btn := range g.completionButtons {
		origY := btn.Y
		btn.Y += slideOffset
		btn.Draw(screen)
		btn.Y = origY
	}
}

func (g *GameScene) drawNextPuzzleCard(screen *ebiten.Image, x, y, w, h float32) {
	if g.nextPuzzle == nil {
		cx := int(x + w/2)
		common.DrawStar(screen, x+w/2, y+84, 22, 10, hudGoldLit, 2, hudGoldBorder)
		g.text.SetAlign(etxt.Center)
		g.text.SetSize(16)
		g.text.SetColor(hudGoldLit)
		g.text.Draw(screen, "Collection Complete!", cx, int(y+134))
		g.text.SetSize(13)
		g.text.SetColor(hudWellValueColor)
		g.text.Draw(screen, "All puzzles solved.", cx, int(y+164))
		g.text.SetColor(hudWellLabelColor)
		g.text.Draw(screen, "Visit Gallery to replay.", cx, int(y+186))
		return
	}

	g.text.SetAlign(etxt.Left)
	g.text.SetSize(11)
	g.text.SetColor(hudWellLabelColor)
	g.text.Draw(screen, "UP NEXT", int(x+14), int(y+22))

	g.text.SetAlign(etxt.Right)
	g.text.SetSize(11)
	g.text.SetColor(compBonusEarned)
	g.text.Draw(screen, "Unlocked!", int(x+w-14), int(y+22))

	const pad float32 = 14
	thumbX := x + pad
	thumbY := y + 36
	thumbW := w - 2*pad
	const thumbH float32 = 158

	if g.nextPuzzle.img != nil {
		iw := float64(g.nextPuzzle.img.Bounds().Dx())
		ih := float64(g.nextPuzzle.img.Bounds().Dy())
		scale := math.Min(float64(thumbW-4)/iw, float64(thumbH-4)/ih)
		dw := iw * scale
		dh := ih * scale
		dx := float64(thumbX) + (float64(thumbW)-dw)/2
		dy := float64(thumbY) + (float64(thumbH)-dh)/2

		common.DrawRoundedPanel(screen, float32(dx)-2, float32(dy)-2, float32(dw)+4, float32(dh)+4, 8, hudWellTop, 1.5, hudGoldBorder, false)
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(dx, dy)
		op.Filter = ebiten.FilterLinear
		screen.DrawImage(g.nextPuzzle.img, op)
	}

	cat := g.nextPuzzle.category
	if len(cat) > 0 {
		cat = strings.ToUpper(cat[:1]) + cat[1:]
	}
	g.text.SetAlign(etxt.Center)
	g.text.SetSize(16)
	g.text.SetColor(hudWellValueColor)
	g.text.Draw(screen, g.nextPuzzle.name, int(x+w/2), int(y+h-44))

	g.text.SetSize(13)
	g.text.SetColor(hudWellLabelColor)
	g.text.Draw(screen, fmt.Sprintf("%s • %d pcs", cat, g.nextPuzzle.pieceCount), int(x+w/2), int(y+h-22))
}

func drawBonusRow(text *common.TextRenderer, dst *ebiten.Image, leftX, rightX, y int, label, value string, valueColor color.Color) {
	text.SetSize(13)
	text.SetAlign(etxt.Left)
	if valueColor == compBonusMuted {
		text.SetColor(compBonusMuted)
	} else {
		text.SetColor(hudWellValueColor)
	}
	text.Draw(dst, label, leftX, y)

	text.SetAlign(etxt.Right)
	text.SetColor(valueColor)
	text.Draw(dst, value, rightX, y)
}

func formatScore(v int32) string {
	s := strconv.FormatInt(int64(v), 10)
	if len(s) <= 3 {
		return s
	}
	neg := s[0] == '-'
	if neg {
		s = s[1:]
	}
	n := len(s)
	out := make([]byte, 0, n+(n-1)/3+1)
	if neg {
		out = append(out, '-')
	}
	for i := 0; i < n; i++ {
		if i > 0 && (n-i)%3 == 0 {
			out = append(out, ',')
		}
		out = append(out, s[i])
	}
	return string(out)
}
