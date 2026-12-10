package home

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/tinne26/etxt"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/common"
)

type SettingsScene struct {
	backBtn        *common.Button
	title          *common.TextRenderer
	body           *common.TextRenderer
	sfxSlider      *common.Slider
	musicSlider    *common.Slider
	prevSFXValue   int
	prevMusicValue int
}

func NewSettingsScene(context *common.SceneContext) *SettingsScene {
	settings := common.GetSettings()
	const cardW float32 = 460
	cardX := (float32(common.ScreenWidth) - cardW) / 2
	sliderX := cardX + 55
	sfxSlider := common.NewSlider(sliderX, 240, 300, 40, 0, 100, 1)
	sfxSlider.Value = int(settings.SFXVolume * 100)
	musicSlider := common.NewSlider(sliderX, 325, 300, 40, 0, 100, 1)
	musicSlider.Value = int(settings.MusicVolume * 100)

	return &SettingsScene{
		title: common.NewTextRenderer(common.RobotoBoldFontName, common.TitleColor, 32, etxt.Center),
		body:  common.NewTextRenderer(common.RobotoRegularFontName, common.BodyTextColor, 22, etxt.Left),
		backBtn: common.NewButton(
			common.ButtonTypeNormal, common.ButtonColorSecondary, common.ButtonSizeSmall,
			20, 12,
			"Back",
			common.ButtonOption.WithFontSize(18),
			common.ButtonOption.WithFontColor(common.BodyTextColor),
			common.ButtonOption.WithOnClick(func() {
				context.SceneManager.SetScene("home")
			}),
		),
		sfxSlider:      sfxSlider,
		musicSlider:    musicSlider,
		prevSFXValue:   sfxSlider.Value,
		prevMusicValue: musicSlider.Value,
	}
}

func (s *SettingsScene) Update(context *common.SceneContext) error {
	s.backBtn.Update(context)
	s.sfxSlider.Update()
	if s.sfxSlider.Value != s.prevSFXValue {
		s.prevSFXValue = s.sfxSlider.Value
		vol := float64(s.sfxSlider.Value) / 100.0
		if common.AudioManager != nil {
			common.AudioManager.SetSFXVolume(vol)
		}
		common.GetSettings().SFXVolume = vol
		common.SaveSettings()
	}

	s.musicSlider.Update()
	if s.musicSlider.Value != s.prevMusicValue {
		s.prevMusicValue = s.musicSlider.Value
		vol := float64(s.musicSlider.Value) / 100.0
		if common.AudioManager != nil {
			common.AudioManager.SetMusicVolume(vol)
		}
		common.GetSettings().MusicVolume = vol
		common.SaveSettings()
	}

	return nil
}

func (s *SettingsScene) Draw(screen *ebiten.Image, context *common.SceneContext) {
	common.DrawLinenBackground(screen)

	const headerH float32 = 64
	common.DrawSceneHeader(screen, headerH)

	s.title.SetSize(30)
	s.title.Draw(screen, "Settings", common.ScreenWidth/2, 32)
	s.backBtn.Draw(screen)

	const cardW float32 = 460
	const cardH float32 = 250
	cardX := (float32(common.ScreenWidth) - cardW) / 2
	cardY := float32(150)
	common.DrawRoundedShadow(screen, cardX, cardY, cardW, cardH, 16, common.ShadowColorDark, 0, 5)
	common.DrawRoundedPanel(screen, cardX, cardY, cardW, cardH, 16, common.SurfaceColor, 1.5, common.BorderColor, false)

	sliderX := int(cardX + 55)

	s.body.SetColor(common.AccentColor)
	s.body.SetSize(18)
	s.body.SetAlign(etxt.Center)
	s.body.Draw(screen, "AUDIO", common.ScreenWidth/2, int(cardY)+34)

	s.body.SetAlign(etxt.Left)
	s.body.SetColor(common.BodyTextColor)
	s.body.SetSize(18)
	s.body.Draw(screen, "SFX Volume", sliderX, 222)
	s.sfxSlider.Draw(screen)
	s.body.SetColor(common.MutedTextColor)
	s.body.Draw(screen, fmt.Sprintf("%d%%", s.sfxSlider.Value), sliderX+314, 260)

	s.body.SetColor(common.BodyTextColor)
	s.body.Draw(screen, "Music Volume", sliderX, 307)
	s.musicSlider.Draw(screen)
	s.body.SetColor(common.MutedTextColor)
	s.body.Draw(screen, fmt.Sprintf("%d%%", s.musicSlider.Value), sliderX+314, 345)
}
