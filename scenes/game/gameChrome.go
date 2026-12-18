package game

import (
	"fmt"
	"image/color"
	"math"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/common"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/tinne26/etxt"
)

func createBackground(puzzleImage *ebiten.Image, text *common.TextRenderer, pictureName string) *ebiten.Image {
	bg := ebiten.NewImage(common.ScreenWidth, common.ScreenHeight)
	drawBackground(bg, puzzleImage)
	drawFloatingPills(bg, text, pictureName)

	hudImg := buildHUDFrameCache(text)
	hudImageOpt := &ebiten.DrawImageOptions{}
	hudImageOpt.GeoM.Translate(hudX, hudY)
	bg.DrawImage(hudImg, hudImageOpt)
	hudImg.Deallocate()

	return bg
}

func drawBackground(target *ebiten.Image, puzzleImage *ebiten.Image) {
	common.DrawWoodBackground(target)

	// Subtle tabletop mat framing the target puzzle area
	if puzzleImage != nil {
		pw := float32(puzzleImage.Bounds().Dx())
		ph := float32(puzzleImage.Bounds().Dy())
		px := (float32(common.ScreenWidth) - pw) / 2
		py := (float32(common.ScreenHeight) - ph) / 2

		matBg := color.RGBA{R: 11, G: 8, B: 7, A: 64}         // #2D211B @ 25% (premultiplied)
		matBorder := color.RGBA{R: 107, G: 68, B: 35, A: 255} // #6B4423
		common.DrawRoundedPanel(target, px-8, py-8, pw+16, ph+16, 12, matBg, 4, matBorder, false)
	}
}

func drawFloatingPills(target *ebiten.Image, text *common.TextRenderer, pictureName string) {
	const pillH float32 = 55
	const topPillY float32 = 12
	botPillY := float32(common.ScreenHeight) - pillH - 12
	hudTop := common.HudBackgroundColor
	hudBot := color.RGBA{R: 222, G: 214, B: 201, A: 235}

	// Top-left info pill + picture title
	common.DrawGradientRoundedPanel(target, 16, topPillY, 350, pillH, 12, hudTop, hudBot, 1.5, common.BorderColor, true)
	text.SetColor(common.TitleColor)
	text.SetSize(20)
	text.SetAlign(etxt.Left)
	text.Draw(target, pictureName, 34, int(math.Round(float64(topPillY+pillH/2))))

	// Top-right action pill
	common.DrawGradientRoundedPanel(target, float32(common.ScreenWidth)-236-16, topPillY, 236, pillH, 12, hudTop, hudBot, 1.5, common.BorderColor, true)
	// Bottom-left toggle pill
	common.DrawGradientRoundedPanel(target, 16, botPillY, 232, pillH, 12, hudTop, hudBot, 1.5, common.BorderColor, true)
	// Bottom-right stats pill
	common.DrawGradientRoundedPanel(target, float32(common.ScreenWidth)-250-16, botPillY, 250, pillH, 12, hudTop, hudBot, 1.5, common.BorderColor, true)
}

func (g *GameScene) handleButtonClicks(context *common.SceneContext) {
	for _, button := range g.headerButtons {
		if !button.Clicked() {
			continue
		}
		g.frame.MarkDirty()
		switch button.Label {
		case "Home":
			context.SceneManager.SetScene("home")
		case "Restart":
			context.SceneManager.SetScene("game")
		}
	}

	for _, button := range g.footerButtons {
		if !button.Clicked() {
			continue
		}
		g.frame.MarkDirty()
		switch button.Label {
		case "Image":
			g.showImage = !g.showImage
		case "Ghost":
			g.showGhost = !g.showGhost
			if !g.ghostViewed && g.showGhost {
				g.ghostViewed = true
			}
		}
	}
}

func (g *GameScene) drawFooter(screen *ebiten.Image) {
	const pillH float32 = 55
	pillY := float32(common.ScreenHeight) - pillH - 12

	// Bottom-right stats pill (baked into boardBg)
	const rightPillW float32 = 250
	rightPillX := float32(common.ScreenWidth) - rightPillW - 16

	g.text.SetColor(common.MutedTextColor)
	g.text.SetSize(16)
	g.text.SetAlign(etxt.Center)
	g.text.Draw(
		screen,
		fmt.Sprintf("%d pieces  •  %d moves", g.puzzle.PieceCount, g.moves),
		int(rightPillX+rightPillW/2),
		int(pillY+pillH/2),
	)

	if g.showImage {
		g.previewImage.Draw(screen)
	}
}
