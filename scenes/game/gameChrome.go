package game

import (
	"fmt"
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
	target.DrawImage(common.Resources.BaseTabletopBackground(), nil)

	// Stitched felt tabletop mat framing the target puzzle area
	if puzzleImage != nil {
		pw := float32(puzzleImage.Bounds().Dx())
		ph := float32(puzzleImage.Bounds().Dy())
		px := (float32(common.ScreenWidth) - pw) / 2
		py := (float32(common.ScreenHeight) - ph) / 2

		common.DrawTableMat(target, px-10, py-10, pw+20, ph+20)
	}
}

func drawFloatingPills(target *ebiten.Image, text *common.TextRenderer, pictureName string) {
	const pillH float32 = 55
	const topPillY float32 = 12
	botPillY := float32(common.ScreenHeight) - pillH - 12

	// Top-left info pill (< Back + picture title)
	common.DrawGradientRoundedPanel(target, 16, topPillY, 350, pillH, 12, common.TableParchTop, common.TableParchBot, 1.5, common.TableGoldBorder, true)
	text.SetColor(common.TableInkDark)
	text.SetSize(20)
	text.SetAlign(etxt.Left)
	text.Draw(target, pictureName, 140, int(math.Round(float64(topPillY+pillH/2))))

	// Top-right action pill (Restart)
	common.DrawGradientRoundedPanel(target, float32(common.ScreenWidth)-124-16, topPillY, 124, pillH, 12, common.TableParchTop, common.TableParchBot, 1.5, common.TableGoldBorder, true)
	// Bottom-left control pill (Image | Ghost | Hint)
	common.DrawGradientRoundedPanel(target, 16, botPillY, 348, pillH, 12, common.TableParchTop, common.TableParchBot, 1.5, common.TableGoldBorder, true)
	// Bottom-right stats pill
	common.DrawGradientRoundedPanel(target, float32(common.ScreenWidth)-250-16, botPillY, 250, pillH, 12, common.TableParchTop, common.TableParchBot, 1.5, common.TableGoldBorder, true)
}

func (g *GameScene) handleButtonClicks(context *common.SceneContext) bool {
	clicked := false
	for _, button := range g.headerButtons {
		if !button.Clicked() {
			continue
		}
		clicked = true
		g.frame.MarkDirty()
		switch button.Label {
		case "< Back":
			context.SceneManager.SetScene("startGame")
		case "Restart":
			context.SceneManager.SetScene("game")
		}
	}

	for _, button := range g.footerButtons {
		if !button.Clicked() {
			continue
		}
		clicked = true
		g.frame.MarkDirty()
		switch button.Label {
		case "Image":
			g.showImage = !g.showImage
		case "Ghost":
			g.showGhost = !g.showGhost
			targetAlpha := 0.0
			if g.showGhost {
				targetAlpha = 0.35
				if !g.ghostViewed {
					g.ghostViewed = true
				}
			}
			g.ghostTween.Start(g.ghostAlpha, targetAlpha, 0.18, common.EaseInOutQuad)
		case "Hint":
			g.triggerHint()
		}
	}
	return clicked
}

func (g *GameScene) isPointerOnButton() bool {
	for _, button := range g.headerButtons {
		if button.Hovered() || button.Pressed() || button.Clicked() {
			return true
		}
	}
	for _, button := range g.footerButtons {
		if button.Hovered() || button.Pressed() || button.Clicked() {
			return true
		}
	}
	return false
}

func (g *GameScene) drawFooter(screen *ebiten.Image) {
	const pillH float32 = 55
	pillY := float32(common.ScreenHeight) - pillH - 12

	// Bottom-right stats pill (baked into boardBg)
	const rightPillW float32 = 250
	rightPillX := float32(common.ScreenWidth) - rightPillW - 16

	pieceCount := 0
	if g.puzzle != nil {
		pieceCount = g.puzzle.PieceCount
	}
	g.text.SetColor(common.TableInkDark)
	g.text.SetSize(16)
	g.text.SetAlign(etxt.Center)
	g.text.Draw(
		screen,
		fmt.Sprintf("%d pieces  •  %d moves", pieceCount, g.moves),
		int(rightPillX+rightPillW/2),
		int(pillY+pillH/2),
	)

	if g.showImage && g.previewImage != nil {
		g.previewImage.Draw(screen)
	}
}
