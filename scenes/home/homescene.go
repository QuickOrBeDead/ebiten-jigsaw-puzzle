package home

import (
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/tinne26/etxt"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/common"
)

type HomeScene struct {
	playBtn      *common.Button
	howToPlayBtn *common.Button
	settingsBtn  *common.Button
	creditsBtn   *common.Button
	quitBtn      *common.Button
	text         *common.TextRenderer
	background   *ebiten.Image

	frame common.CachedLayer
	stage common.Stage
	power common.PowerController
}

func NewHomeScene(context *common.SceneContext) *HomeScene {
	ebiten.SetScreenClearedEveryFrame(false)
	ebiten.SetVsyncEnabled(true)

	text := common.NewTextRenderer(common.RobotoBoldFontName, common.TitleColor, 40, etxt.Center)

	gapY := float32(14)
	startX := (float32(common.ScreenWidth) - 284) / 2
	topY := float32(252)

	primaryBtnOpts := []common.ButtonOptFunc{
		common.ButtonOption.WithFontSize(22),
		common.ButtonOption.WithFontColor(common.TableInkDark),
	}
	secondaryBtnOpts := []common.ButtonOptFunc{
		common.ButtonOption.WithFontSize(19),
		common.ButtonOption.WithFontColor(common.TableInkDark),
	}

	h := &HomeScene{
		text:          text,
		background:    drawBackground(text),
		frame:      common.NewCachedLayer(0, 0, common.ScreenWidth, common.ScreenHeight),
		power:      common.NewPowerController(),
		playBtn: common.NewButton(
			common.ButtonTypeNormal, common.ButtonColorGold, common.ButtonSizeBig,
			startX, topY,
			"Play",
			append(primaryBtnOpts,
				common.ButtonOption.WithOnClick(func() {
					context.SceneManager.SetScene("saveSlots")
				}),
			)...,
		),
		howToPlayBtn: common.NewButton(
			common.ButtonTypeNormal, common.ButtonColorSecondary, common.ButtonSizeBig,
			startX, topY+(60+gapY)*1,
			"How to Play",
			append(secondaryBtnOpts,
				common.ButtonOption.WithOnClick(func() {
					context.SceneManager.SetScene("howToPlay")
				}),
			)...,
		),
		settingsBtn: common.NewButton(
			common.ButtonTypeNormal, common.ButtonColorSecondary, common.ButtonSizeBig,
			startX, topY+(60+gapY)*2,
			"Settings",
			append(secondaryBtnOpts,
				common.ButtonOption.WithOnClick(func() {
					context.SceneManager.SetScene("settings")
				}),
			)...,
		),
		creditsBtn: common.NewButton(
			common.ButtonTypeNormal, common.ButtonColorSecondary, common.ButtonSizeBig,
			startX, topY+(60+gapY)*3,
			"Credits",
			append(secondaryBtnOpts,
				common.ButtonOption.WithOnClick(func() {
					context.SceneManager.SetScene("credits")
				}),
			)...,
		),
		quitBtn: common.NewButton(
			common.ButtonTypeNormal, common.ButtonColorSecondary, common.ButtonSizeBig,
			startX, topY+(60+gapY)*4,
			"Quit",
			secondaryBtnOpts...,
		),
	}

	h.stage.Add(h.playBtn)
	h.stage.Add(h.howToPlayBtn)
	h.stage.Add(h.settingsBtn)
	h.stage.Add(h.creditsBtn)
	h.stage.Add(h.quitBtn)

	return h
}

func (h *HomeScene) Init() {
	h.frame.MarkDirty()
	h.power.Reset()
}

func drawBackground(text *common.TextRenderer) *ebiten.Image {
	const matY float32 = 42
	matH := float32(common.ScreenHeight) - 2*matY
	background := common.BuildTabletopBackground(common.TabletopProps{
		TopLeft:  "props/prop_home_lamp.png",
		BotLeft:  "props/prop_coffee.png",
		TopRight: "props/prop_box.png",
		BotRight: "props/prop_candle.png",
	}, common.TableMatX, matY, common.TableMatW, matH, false)

	const cardW float32 = 440
	const cardH float32 = 544
	cardX := (float32(common.ScreenWidth) - cardW) / 2
	cardY := (float32(common.ScreenHeight) - cardH) / 2

	common.DrawGradientRoundedPanel(background, cardX, cardY, cardW, cardH, 16, common.TableParchTop, common.TableParchBot, 2.5, common.TableGoldBorder, true)

	// Espresso title banner inside the card
	const bannerPad float32 = 24
	const bannerH float32 = 96
	bx := cardX + bannerPad
	by := cardY + 24
	bw := cardW - 2*bannerPad
	common.DrawGradientRoundedPanel(background, bx, by, bw, bannerH, 14, common.TableWellBot, common.TableWellTop, 2, common.TableGoldBorder, false)
	common.DrawBrassRivet(background, bx+14, by+bannerH/2, 3.5)
	common.DrawBrassRivet(background, bx+bw-14, by+bannerH/2, 3.5)

	text.SetColor(common.TableGoldLit)
	text.SetSize(38)
	text.SetAlign(etxt.Center)
	text.Draw(background, "Jigsaw Puzzle", common.ScreenWidth/2, int(by+38))

	text.SetColor(common.TableLabelColor)
	text.SetSize(14)
	text.SetAlign(etxt.Center)
	text.Draw(background, "Unwind with a quiet puzzle on the table", common.ScreenWidth/2, int(by+72))

	return background
}

func (h *HomeScene) Update(context *common.SceneContext) error {
	now := time.Now()
	mx, my := ebiten.CursorPosition()

	hasInput := h.stage.Update(context)
	if h.quitBtn.Clicked() {
		return ebiten.Termination
	}

	h.power.Update(now, mx, my, hasInput)
	return nil
}

func (h *HomeScene) MarkDirty() {
	h.frame.MarkDirty()
}

func (h *HomeScene) Draw(screen *ebiten.Image, context *common.SceneContext) {
	if h.frame.IsDirty() {
		h.frame.Draw(screen, h.renderFrame)
		return
	}

	if h.stage.PaintPatch(h.frame.Image(), h.background) {
		screen.DrawImage(h.frame.Image(), nil)
	}
}

func (h *HomeScene) renderFrame(dst *ebiten.Image) {
	dst.DrawImage(h.background, nil)
	h.stage.DrawAll(dst)
}
