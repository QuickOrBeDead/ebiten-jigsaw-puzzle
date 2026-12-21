package home

import (
	"fmt"
	"image"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/tinne26/etxt"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/common"
)

type SettingsScene struct {
	backBtn      *common.Button
	title        *common.TextRenderer
	background   *ebiten.Image
	sfxSlider    *common.Slider
	prevSFXValue int
	wellRect     image.Rectangle
	wellX        float32
	wellY        float32
	wellW        float32

	frame       common.CachedLayer
	stage       common.Stage
	power         common.PowerController
	sliderDirty   bool
	settingsDirty bool
}

func NewSettingsScene(context *common.SceneContext) *SettingsScene {
	ebiten.SetScreenClearedEveryFrame(false)
	ebiten.SetVsyncEnabled(true)

	settings := common.GetSettings()
	const cardW float32 = 520
	const cardH float32 = 210
	cardX := (float32(common.ScreenWidth) - cardW) / 2
	cardY := common.TableMatY + (common.TableMatH-cardH)/2
	wellX := cardX + 32
	wellY := cardY + 72
	wellW := cardW - 64
	const wellH float32 = 104
	sliderX := wellX + 24
	sliderY := cardY + 122
	sfxSlider := common.NewSlider(sliderX, sliderY, wellW-48, 40, 0, 100, 1)
	sfxSlider.Value = int(settings.SFXVolume * 100)

	title := common.NewTextRenderer(common.RobotoBoldFontName, common.TitleColor, 32, etxt.Center)
	bg := drawSettingsBackground(title, cardX, cardY, cardW, cardH, wellX, wellY, wellW, wellH)

	s := &SettingsScene{
		title:        title,
		background:   bg,
		sfxSlider:    sfxSlider,
		prevSFXValue: sfxSlider.Value,
		wellRect:     image.Rect(int(wellX), int(wellY), int(wellX+wellW), int(wellY+wellH)),
		wellX:        wellX,
		wellY:        wellY,
		wellW:        wellW,
		frame:        common.NewCachedLayer(0, 0, common.ScreenWidth, common.ScreenHeight),
		power:        common.NewPowerController(),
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

func drawSettingsBackground(title *common.TextRenderer, cardX, cardY, cardW, cardH, wellX, wellY, wellW, wellH float32) *ebiten.Image {
	bg := common.BuildTabletopBackground(common.TabletopProps{
		TopLeft:  "props/prop_settings_gear.png",
		BotLeft:  "props/prop_coffee.png",
		TopRight: "props/prop_home_lamp.png",
		BotRight: "props/prop_candle.png",
	}, common.TableMatX, common.TableMatY, common.TableMatW, common.TableMatH, false)

	common.DrawTitlePill(bg, title, "Settings", float32(common.ScreenWidth)/2, 16, 200, 44)
	common.DrawGradientRoundedPanel(bg, cardX, cardY, cardW, cardH, 16, common.TableParchTop, common.TableParchBot, 2.5, common.TableGoldBorder, true)

	// AUDIO section pill
	const secW float32 = 116
	const secH float32 = 28
	secX := cardX + (cardW-secW)/2
	secY := cardY + 22
	common.DrawGradientRoundedPanel(bg, secX, secY, secW, secH, secH/2, common.TableWellBot, common.TableWellTop, 1.5, common.TableGoldBorder, false)
	title.SetColor(common.TableGoldLit)
	title.SetSize(12)
	title.SetAlign(etxt.Center)
	title.Draw(bg, "AUDIO", int(cardX+cardW/2), int(secY+secH/2))

	// Espresso slider well
	common.DrawGradientRoundedPanel(bg, wellX, wellY, wellW, wellH, 12, common.TableWellTop, common.TableWellBot, 1.5, common.TableGoldBorder, false)

	title.SetAlign(etxt.Left)
	title.SetColor(common.TableValueColor)
	title.SetSize(16)
	title.Draw(bg, "SFX Volume", int(wellX+24), int(wellY+28))

	return bg
}

func (s *SettingsScene) Init() {
	s.frame.MarkDirty()
	s.sliderDirty = false
	s.settingsDirty = false
	s.power.Reset()
}

func (s *SettingsScene) Update(context *common.SceneContext) error {
	now := time.Now()
	mx, my := ebiten.CursorPosition()

	hasInput := s.stage.Update(context)
	if s.sfxSlider.Update() {
		s.sliderDirty = true
		hasInput = true
	}
	if s.sfxSlider.Value != s.prevSFXValue {
		s.prevSFXValue = s.sfxSlider.Value
		vol := float64(s.sfxSlider.Value) / 100.0
		if common.AudioManager != nil {
			common.AudioManager.SetSFXVolume(vol)
		}
		common.GetSettings().SFXVolume = vol
		s.settingsDirty = true
		s.sliderDirty = true
		hasInput = true
	}
	if s.settingsDirty && !s.sfxSlider.Dragging() {
		common.SaveSettings()
		s.settingsDirty = false
	}

	s.power.Update(now, mx, my, hasInput)
	return nil
}

func (s *SettingsScene) MarkDirty() {
	s.frame.MarkDirty()
}

func (s *SettingsScene) Draw(screen *ebiten.Image, context *common.SceneContext) {
	if s.frame.IsDirty() {
		s.frame.Draw(screen, s.renderFrame)
		s.sliderDirty = false
		return
	}

	painted := s.stage.PaintPatch(s.frame.Image(), s.background)
	if s.sliderDirty {
		s.paintSliderPatch(s.frame.Image())
		s.sliderDirty = false
		painted = true
	}
	if painted {
		screen.DrawImage(s.frame.Image(), nil)
	}
}

func (s *SettingsScene) renderFrame(dst *ebiten.Image) {
	dst.DrawImage(s.background, nil)
	s.stage.DrawAll(dst)
	s.drawSliderSection(dst)
}

func (s *SettingsScene) paintSliderPatch(dst *ebiten.Image) {
	if sub := common.SubImageClamped(s.background, s.wellRect); sub != nil {
		var op ebiten.DrawImageOptions
		op.GeoM.Translate(float64(sub.Bounds().Min.X), float64(sub.Bounds().Min.Y))
		dst.DrawImage(sub, &op)
	}
	s.drawSliderSection(dst)
}

func (s *SettingsScene) drawSliderSection(dst *ebiten.Image) {
	s.title.SetAlign(etxt.Right)
	s.title.SetColor(common.TableGoldLit)
	s.title.SetSize(16)
	s.title.Draw(dst, fmt.Sprintf("%d%%", s.sfxSlider.Value), int(s.wellX+s.wellW-24), int(s.wellY+28))
	s.sfxSlider.Draw(dst)
}
