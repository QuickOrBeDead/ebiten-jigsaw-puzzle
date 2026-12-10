package home

import (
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
}

func NewHomeScene(context *common.SceneContext) *HomeScene {
	text := common.NewTextRenderer(common.RobotoBoldFontName, common.TitleColor, 40, etxt.Center)

	gapY := float32(16)
	startX := (float32(common.ScreenWidth) - 284) / 2
	topY := float32(235)

	primaryBtnOpts := []common.ButtonOptFunc{
		common.ButtonOption.WithFontSize(22),
		common.ButtonOption.WithFontColor(common.PrimaryTextColor),
	}
	secondaryBtnOpts := []common.ButtonOptFunc{
		common.ButtonOption.WithFontSize(20),
		common.ButtonOption.WithFontColor(common.BodyTextColor),
	}

	return &HomeScene{
		text:       text,
		background: drawBackground(text),
		playBtn: common.NewButton(
			common.ButtonTypeNormal, common.ButtonColorPrimary, common.ButtonSizeBig,
			startX, topY,
			"Play",
			append(primaryBtnOpts,
				common.ButtonOption.WithOnClick(func() {
					context.SceneManager.SetScene("startGame")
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
}

func drawBackground(text *common.TextRenderer) *ebiten.Image {
	background := ebiten.NewImage(common.ScreenWidth, common.ScreenHeight)
	common.DrawLinenBackground(background)

	const cardW float32 = 440
	const cardH float32 = 580
	cardX := (float32(common.ScreenWidth) - cardW) / 2
	cardY := (float32(common.ScreenHeight) - cardH) / 2

	common.DrawRoundedShadow(background, cardX, cardY, cardW, cardH, 18, common.ShadowColorDark, 0, 6)
	common.DrawRoundedPanel(background, cardX, cardY, cardW, cardH, 18, common.SurfaceColor, 1.5, common.BorderColor, false)

	text.SetColor(common.TitleColor)
	text.SetSize(42)
	text.SetAlign(etxt.Center)
	text.Draw(background, "Jigsaw Puzzle", common.ScreenWidth/2, int(cardY+78))

	text.SetColor(common.MutedTextColor)
	text.SetSize(16)
	text.SetAlign(etxt.Center)
	text.Draw(background, "Unwind with a quiet puzzle on the table", common.ScreenWidth/2, int(cardY+118))

	return background
}

func (h *HomeScene) Update(context *common.SceneContext) error {
	h.playBtn.Update(context)
	h.howToPlayBtn.Update(context)
	h.settingsBtn.Update(context)
	h.creditsBtn.Update(context)
	h.quitBtn.Update(context)
	if h.quitBtn.Clicked() {
		return ebiten.Termination
	}

	return nil
}

func (h *HomeScene) Draw(screen *ebiten.Image, context *common.SceneContext) {
	screen.DrawImage(h.background, nil)
	h.playBtn.Draw(screen)
	h.howToPlayBtn.Draw(screen)
	h.settingsBtn.Draw(screen)
	h.creditsBtn.Draw(screen)
	h.quitBtn.Draw(screen)
}
