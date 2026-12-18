package game

import (
	"fmt"
	"image/color"
	"math"
	"strconv"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/common"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/tinne26/etxt"
)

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

const (
	compCardW   float32 = 460
	compCardH   float32 = 506
	compCardPad float32 = 22
	compCardX   float32 = (float32(common.ScreenWidth) - compCardW) / 2
	compCardY   float32 = (float32(common.ScreenHeight)-compCardH)/2 + 16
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
	homeBtn := common.NewButton(
		common.ButtonTypeNormal, common.ButtonColorSecondary, common.ButtonSizeSmall,
		0, 0, "Home",
		append(buttonOptions, common.ButtonOption.WithFontSize(16))...,
	)
	replayBtn := common.NewButton(
		common.ButtonTypeNormal, common.ButtonColorSecondary, common.ButtonSizeSmall,
		0, 0, "Replay",
		append(buttonOptions, common.ButtonOption.WithFontSize(16))...,
	)
	nextBtn := common.NewButton(
		common.ButtonTypeNormal, common.ButtonColorPrimary, common.ButtonSizeNormal,
		0, 0, "Next Puzzle",
		append(buttonOptions,
			common.ButtonOption.WithFontColor(color.White),
			common.ButtonOption.WithFontSize(16),
		)...,
	)

	const gap float32 = 12
	totalW := homeBtn.Width() + gap + replayBtn.Width() + gap + nextBtn.Width()
	x := compCardX + (compCardW-totalW)/2
	btnRowY := compCardY + compCardH - compCardPad - nextBtn.Height()

	homeBtn.X = x
	homeBtn.Y = btnRowY + (nextBtn.Height()-homeBtn.Height())/2
	x += homeBtn.Width() + gap

	replayBtn.X = x
	replayBtn.Y = btnRowY + (nextBtn.Height()-replayBtn.Height())/2
	x += replayBtn.Width() + gap

	nextBtn.X = x
	nextBtn.Y = btnRowY

	return []*common.Button{homeBtn, replayBtn, nextBtn}
}

func (g *GameScene) updateCompletionButtons(context *common.SceneContext) bool {
	hasInput := false
	for _, btn := range g.completionButtons {
		if btn.Update(context) {
			hasInput = true
			g.frame.MarkDirty()
		}
		if !btn.Clicked() {
			continue
		}
		hasInput = true
		g.frame.MarkDirty()
		switch btn.Label {
		case "Home":
			context.SceneManager.SetScene("home")
		case "Replay":
			context.SceneManager.SetScene("game")
		case "Next Puzzle":
			context.SceneManager.SetScene("startGame")
		}
	}
	return hasInput
}

func (g *GameScene) drawCompletionBanner(screen *ebiten.Image) {
	// Dim backdrop
	vector.FillRect(screen, 0, 0, float32(common.ScreenWidth), float32(common.ScreenHeight), compDimColor, false)

	// Main gold card
	common.DrawGradientRoundedPanel(screen, compCardX, compCardY, compCardW, compCardH, 22, hudGoldTop, hudGoldBottom, 2.5, hudGoldBorder, true)

	// Side rivets
	for _, rx := range [2]float32{compCardX + 20, compCardX + compCardW - 20} {
		rivet := &vector.Path{}
		rivet.Arc(rx, compCardY+26, 5, 0, 2*math.Pi, vector.Clockwise)
		common.FillPathWithColor(screen, rivet, 0, 0, hudGoldFill, true)
		common.StrokePathWithColor(screen, rivet, 0, 0, 2, hudGoldBorder, true)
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
	common.DrawStar(screen, centerX-54, compCardY+2, 22, 10, s1Fill, 2.5, hudGoldBorder)
	common.DrawStar(screen, centerX+54, compCardY+2, 22, 10, s3Fill, 2.5, hudGoldBorder)
	common.DrawStar(screen, centerX, compCardY-10, 30, 13.5, s2Fill, 3, hudGoldBorder)

	// Title & subtitle
	g.text.SetAlign(etxt.Center)
	g.text.SetColor(hudWellFill)
	g.text.SetSize(26)
	g.text.Draw(screen, "Puzzle Completed!", int(centerX), int(compCardY+54))

	g.text.SetColor(compSubtitleColor)
	g.text.SetSize(13)
	g.text.Draw(screen, fmt.Sprintf("%s  •  %d Pieces", g.pictureName, g.puzzle.PieceCount), int(centerX), int(compCardY+76))

	innerX := compCardX + compCardPad
	innerW := compCardW - 2*compCardPad
	s := g.scoreSummary

	// Final score hero well
	heroY := compCardY + 94
	const heroH float32 = 76
	common.DrawGradientRoundedPanel(screen, innerX, heroY, innerW, heroH, 16, hudWellTop, hudWellBottom, 2, hudGoldBorder, false)
	g.text.SetColor(hudWellLabelColor)
	g.text.SetSize(11)
	g.text.Draw(screen, "FINAL SCORE", int(centerX), int(heroY+20))
	g.text.SetColor(hudGoldLit)
	g.text.SetSize(38)
	g.text.Draw(screen, formatScore(s.finalScore), int(centerX), int(heroY+50))

	// Time & Moves wells
	statsY := heroY + heroH + 12
	const statH float32 = 42
	const statGap float32 = 10
	statW := (innerW - statGap) / 2
	drawCompStatWell(screen, g.text, innerX, statsY, statW, statH, "TIME", g.getElapsedTime())
	drawCompStatWell(screen, g.text, innerX+statW+statGap, statsY, statW, statH, "MOVES", strconv.Itoa(g.moves))

	// Score breakdown panel
	panelY := statsY + statH + 12
	const panelH float32 = 186
	common.DrawGradientRoundedPanel(screen, innerX, panelY, innerW, panelH, 14, hudWellTop, compBreakdownBot, 1.5, hudGoldBorder, false)

	rowLeft := int(innerX + 16)
	rowRight := int(innerX + innerW - 16)
	g.text.SetAlign(etxt.Left)
	g.text.SetColor(hudWellLabelColor)
	g.text.SetSize(11)
	g.text.Draw(screen, "SCORE BREAKDOWN", rowLeft, int(panelY+18))
	vector.FillRect(screen, innerX+14, panelY+28, innerW-28, 1, compDividerColor, false)

	y := int(panelY + 46)
	drawBonusRow(g.text, screen, rowLeft, rowRight, y, fmt.Sprintf("Base Score (%d × 50)", g.puzzle.PieceCount), formatScore(s.baseScore), hudWellValueColor)
	y += 22
	drawBonusRow(g.text, screen, rowLeft, rowRight, y, "Combo Bonus", "+"+formatScore(s.comboBonus), compBonusEarned)
	y += 22
	drawBonusRow(g.text, screen, rowLeft, rowRight, y, fmt.Sprintf("Completion Bonus (%d × 25)", g.puzzle.PieceCount), "+"+formatScore(s.completionBonus), compBonusEarned)
	y += 22
	drawBonusRow(g.text, screen, rowLeft, rowRight, y, fmt.Sprintf("Efficiency Bonus (%d%%)", s.efficiencyPct), "+"+formatScore(s.efficiencyBonus), compBonusEarned)

	vector.FillRect(screen, innerX+14, float32(y+11), innerW-28, 1, compDividerColor, false)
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
		g.text.Draw(screen, fmt.Sprintf("Total Multiplier: ×%.2f (+%s)", s.multiplier, formatScore(s.multiplierBonus)), int(centerX), int(panelY+panelH-14))
	}

	// Action buttons
	for _, btn := range g.completionButtons {
		btn.Draw(screen)
	}
}

func drawCompStatWell(dst *ebiten.Image, text *common.TextRenderer, x, y, w, h float32, label, value string) {
	common.DrawGradientRoundedPanel(dst, x, y, w, h, 14, hudWellTop, hudWellBottom, 1.5, hudGoldBorder, false)
	midY := int(y + h/2)
	text.SetAlign(etxt.Left)
	text.SetSize(12)
	text.SetColor(hudWellLabelColor)
	text.Draw(dst, label, int(x+14), midY)

	text.SetAlign(etxt.Right)
	text.SetSize(16)
	text.SetColor(hudWellValueColor)
	text.Draw(dst, value, int(x+w-14), midY)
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
