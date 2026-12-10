package home

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/tinne26/etxt"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/common"
)

type HowToPlayScene struct {
	backBtn *common.Button
	title   *common.TextRenderer
	body    *common.TextRenderer
}

func NewHowToPlayScene(context *common.SceneContext) *HowToPlayScene {
	return &HowToPlayScene{
		title: common.NewTextRenderer(common.RobotoBoldFontName, common.TitleColor, 30, etxt.Center),
		body:  common.NewTextRenderer(common.RobotoRegularFontName, common.BodyTextColor, 20, etxt.Left),
		backBtn: common.NewButton(
			common.ButtonTypeNormal, common.ButtonColorSecondary, common.ButtonSizeSmall,
			20, 12,
			"Back",
			common.ButtonOption.WithFontSize(17),
			common.ButtonOption.WithFontColor(common.BodyTextColor),
			common.ButtonOption.WithOnClick(func() {
				context.SceneManager.SetScene("home")
			}),
		),
	}
}

func (s *HowToPlayScene) Update(context *common.SceneContext) error {
	s.backBtn.Update(context)
	return nil
}

func (s *HowToPlayScene) Draw(screen *ebiten.Image, context *common.SceneContext) {
	common.DrawLinenBackground(screen)

	const headerH float32 = 64
	common.DrawSceneHeader(screen, headerH)

	s.title.SetAlign(etxt.Center)
	s.title.Draw(screen, "How to Play", common.ScreenWidth/2, 32)
	s.backBtn.Draw(screen)

	const cardW float32 = 760
	const cardH float32 = 470
	cardX := (float32(common.ScreenWidth) - cardW) / 2
	cardY := float32(120)
	common.DrawRoundedShadow(screen, cardX, cardY, cardW, cardH, 16, common.ShadowColorDark, 0, 5)
	common.DrawRoundedPanel(screen, cardX, cardY, cardW, cardH, 16, common.SurfaceColor, 1.5, common.BorderColor, false)

	lines := []string{
		"1. Click \"Play\" on the main menu to browse puzzle images.",
		"2. Select an image from the gallery or upload your own JPG.",
		"3. Choose how many pieces you want (12-300).",
		"4. Drag puzzle pieces from the sides onto the board.",
		"5. Pieces snap together when placed correctly.",
		"",
		"Tips:",
		"• Use the \"Image\" toggle to preview the full picture.",
		"• Use the \"Ghost\" toggle to overlay a faded reference image.",
		"• The progress bar shows completion percentage.",
	}

	y := int(cardY) + 48
	textX := int(cardX) + 44
	for i, line := range lines {
		if i == 6 {
			s.body.SetColor(common.AccentColor)
			s.body.SetSize(20)
		} else {
			s.body.SetColor(common.BodyTextColor)
			s.body.SetSize(19)
		}
		s.body.SetAlign(etxt.Left)
		s.body.Draw(screen, line, textX, y)
		y += 38
	}
}
