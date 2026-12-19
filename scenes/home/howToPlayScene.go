package home

import (
	"fmt"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/tinne26/etxt"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/common"
)

type HowToPlayScene struct {
	backBtn    *common.Button
	background *ebiten.Image
	frame      common.CachedLayer
	stage      common.Stage
	power      common.PowerController
}

func NewHowToPlayScene(context *common.SceneContext) *HowToPlayScene {
	ebiten.SetScreenClearedEveryFrame(false)
	ebiten.SetVsyncEnabled(true)

	title := common.NewTextRenderer(common.RobotoBoldFontName, common.TitleColor, 30, etxt.Center)
	body := common.NewTextRenderer(common.RobotoRegularFontName, common.BodyTextColor, 20, etxt.Left)

	bg := drawHowToPlayBackground(title, body)

	s := &HowToPlayScene{
		background: bg,
		frame:      common.NewCachedLayer(0, 0, common.ScreenWidth, common.ScreenHeight),
		power:      common.NewPowerController(),
		backBtn: common.NewButton(
			common.ButtonTypeNormal, common.ButtonColorGold, common.ButtonSizeSmall,
			common.TableMatX, 16,
			"< Home",
			common.ButtonOption.WithFontSize(17),
			common.ButtonOption.WithFontColor(common.TableInkDark),
			common.ButtonOption.WithOnClick(func() {
				context.SceneManager.SetScene("home")
			}),
		),
	}

	s.stage.Add(s.backBtn)
	return s
}

func drawHowToPlayBackground(title, body *common.TextRenderer) *ebiten.Image {
	bg := common.BuildTabletopBackground(common.TabletopProps{
		TopLeft:  "props/prop_howto_guide.png",
		BotLeft:  "props/prop_cookies.png",
		TopRight: "props/prop_box.png",
		BotRight: "props/prop_candle.png",
	}, common.TableMatX, common.TableMatY, common.TableMatW, common.TableMatH, false)

	common.DrawTitlePill(bg, title, "How to Play", float32(common.ScreenWidth)/2, 16, 220, 44)

	cardW := common.TableMatW - 44
	const cardH float32 = 300
	cardX := (float32(common.ScreenWidth) - cardW) / 2
	cardY := common.TableMatY + (common.TableMatH-cardH)/2
	common.DrawGradientRoundedPanel(bg, cardX, cardY, cardW, cardH, 16, common.TableParchTop, common.TableParchBot, 2.5, common.TableGoldBorder, true)

	steps := []string{
		`Click "Play" and choose or create a Save Slot.`,
		"Pick difficulty: Easy (60), Medium (90), or Hard (120).",
		"Complete puzzles in order to unlock the next picture.",
		"Drag pieces from the sides onto the felt puzzle mat.",
		"Build combos by snapping pieces together quickly!",
	}

	leftX := cardX + 26
	stepY := cardY + 46
	for i, step := range steps {
		bx := leftX
		by := stepY + float32(i)*50 - 13
		common.DrawGradientRoundedPanel(bg, bx, by, 26, 26, 13, common.TableGoldTop, common.TableGoldBot, 1.5, common.TableGoldBorder, false)
		title.SetAlign(etxt.Center)
		title.SetColor(common.TableInkDark)
		title.SetSize(13)
		title.Draw(bg, fmt.Sprintf("%d", i+1), int(bx+13), int(by+13))

		body.SetAlign(etxt.Left)
		body.SetColor(common.TableInkDark)
		body.SetSize(14.5)
		body.Draw(bg, step, int(bx+36), int(by+13))
	}

	// Right-side espresso Tabletop Tips well
	wellW := float32(380)
	wellH := cardH - 48
	wellX := cardX + cardW - wellW - 24
	wellY := cardY + 24
	common.DrawGradientRoundedPanel(bg, wellX, wellY, wellW, wellH, 12, common.TableWellTop, common.TableWellBot, 1.5, common.TableGoldBorder, false)

	title.SetAlign(etxt.Left)
	title.SetColor(common.TableGoldLit)
	title.SetSize(15)
	title.Draw(bg, "TABLETOP TIPS", int(wellX+22), int(wellY+32))

	tips := []string{
		"• Image previews the full picture beside the board.",
		"• Ghost shows a faint guide beneath the mat.",
		"• Hint highlights matching pieces when stuck.",
		"• Skip Ghost & Hints for bonus score multipliers!",
	}
	body.SetAlign(etxt.Left)
	body.SetColor(common.TableValueColor)
	body.SetSize(13.5)
	for i, tip := range tips {
		body.Draw(bg, tip, int(wellX+22), int(wellY+74+float32(i)*44))
	}

	return bg
}

func (s *HowToPlayScene) Init() {
	s.frame.MarkDirty()
	s.power.Reset()
}

func (s *HowToPlayScene) Update(context *common.SceneContext) error {
	now := time.Now()
	mx, my := ebiten.CursorPosition()

	hasInput := s.stage.Update(context)
	s.power.Update(now, mx, my, hasInput)
	return nil
}

func (s *HowToPlayScene) MarkDirty() {
	s.frame.MarkDirty()
}

func (s *HowToPlayScene) Draw(screen *ebiten.Image, context *common.SceneContext) {
	if s.frame.IsDirty() {
		s.frame.Draw(screen, s.renderFrame)
		return
	}

	if s.stage.PaintPatch(s.frame.Image(), s.background) {
		screen.DrawImage(s.frame.Image(), nil)
	}
}

func (s *HowToPlayScene) renderFrame(dst *ebiten.Image) {
	dst.DrawImage(s.background, nil)
	s.stage.DrawAll(dst)
}
