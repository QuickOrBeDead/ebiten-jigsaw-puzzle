package home

import (
	"image"
	"image/color"
	"math"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/tinne26/etxt"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/common"
)

type creditLineType int

const (
	creditBlank creditLineType = iota
	creditTitle
	creditSubtitle
	creditInfo
	creditSection
	creditItem
)

type creditLine struct {
	kind creditLineType
	text string
}

type CreditsScene struct {
	backBtn      *common.Button
	title        *common.TextRenderer
	body         *common.TextRenderer
	section      *common.TextRenderer
	item         *common.TextRenderer
	background   *ebiten.Image
	scrollY      float64
	contentLines []creditLine
	lineHeight   int
	isDragging   bool

	cardRect    image.Rectangle
	frame       common.CachedLayer
	stage       common.Stage
	power       common.PowerController
	scrollDirty bool
}

const creditsLineHeight = 36

func newLine(kind creditLineType, text string) creditLine {
	return creditLine{kind: kind, text: text}
}

func NewCreditsScene(context *common.SceneContext) *CreditsScene {
	ebiten.SetScreenClearedEveryFrame(false)
	ebiten.SetVsyncEnabled(true)

	lines := []creditLine{
		newLine(creditTitle, "Jigsaw Puzzle"),
		newLine(creditBlank, ""),
		newLine(creditSubtitle, "A puzzle game built with Ebitengine."),
		newLine(creditBlank, ""),
		newLine(creditInfo, "Developer: Bora Akgün"),
		newLine(creditInfo, "Source Code: github.com/QuickOrBeDead/ebiten-jigsaw-puzzle"),
		newLine(creditBlank, ""),
		newLine(creditSection, "Libraries"),
		newLine(creditItem, "github.com/tinne26/etxt"),
		newLine(creditItem, "github.com/sqweek/dialog"),
		newLine(creditBlank, ""),
		newLine(creditSection, "Puzzle Images"),
		newLine(creditItem, "AI-generated puzzle & tabletop artwork"),
		newLine(creditBlank, ""),
		newLine(creditSection, "Fonts"),
		newLine(creditItem, "Roboto by Google"),
		newLine(creditBlank, ""),
		newLine(creditSection, "Sound Effects"),
		newLine(creditItem, "Interface Sounds Starter Pack by p0ss (opengameart.org) – CC-BY-SA 3.0"),
		newLine(creditItem, "Well Done by qubodup (opengameart.org) – CC0"),
	}

	title := common.NewTextRenderer(common.RobotoBoldFontName, common.TitleColor, 32, etxt.Center)
	bg := common.BuildTabletopBackground(common.TabletopProps{
		TopLeft:  "props/prop_credits_quill.png",
		BotLeft:  "props/prop_coffee.png",
		TopRight: "props/prop_home_lamp.png",
		BotRight: "props/prop_candle.png",
	}, common.TableMatX, common.TableMatY, common.TableMatW, common.TableMatH, false)

	common.DrawTitlePill(bg, title, "Credits", float32(common.ScreenWidth)/2, 16, 190, 44)
	cardX, cardY, cardW, cardH := creditsCardRect()
	common.DrawGradientRoundedPanel(bg, cardX, cardY, cardW, cardH, 16, common.TableParchTop, common.TableParchBot, 2.5, common.TableGoldBorder, true)

	s := &CreditsScene{
		title:        title,
		body:         common.NewTextRenderer(common.RobotoRegularFontName, common.TableInkDark, 20, etxt.Center),
		section:      common.NewTextRenderer(common.RobotoBoldFontName, common.TableInkScore, 20, etxt.Center),
		item:         common.NewTextRenderer(common.RobotoRegularFontName, common.TableInkDark, 16, etxt.Center),
		background:   bg,
		contentLines: lines,
		lineHeight:   creditsLineHeight,
		cardRect:     image.Rect(int(cardX), int(cardY), int(cardX+cardW), int(cardY+cardH)),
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

func (s *CreditsScene) Init() {
	s.frame.MarkDirty()
	s.scrollDirty = false
	s.power.Reset()
}

func creditsCardRect() (x, y, w, h float32) {
	w = 740
	h = 470
	x = (float32(common.ScreenWidth) - w) / 2
	y = common.TableMatY + (common.TableMatH-h)/2
	return
}

func (s *CreditsScene) totalContentHeight() int {
	return len(s.contentLines) * s.lineHeight
}

func (s *CreditsScene) scrollBarBounds() (barX, barY, barW, barH float32) {
	cx, cy, cw, ch := creditsCardRect()
	return cx + cw - 20, cy + 20, 8, ch - 40
}

func (s *CreditsScene) maxScroll() float64 {
	_, _, _, ch := creditsCardRect()
	viewportH := int(ch - 56)
	maxS := s.totalContentHeight() - viewportH
	if maxS < 0 {
		return 0
	}
	return float64(maxS)
}

func (s *CreditsScene) thumbSize() (float64, float64) {
	_, barY, _, barH := s.scrollBarBounds()
	maxS := s.maxScroll()
	thumbH := float64(barH) * float64(barH) / float64(s.totalContentHeight())
	thumbY := float64(barY)
	if maxS > 0 {
		thumbY = float64(barY) + (float64(barH)-thumbH)*s.scrollY/maxS
	}
	return thumbH, thumbY
}

func (s *CreditsScene) Update(context *common.SceneContext) error {
	now := time.Now()
	mx, my := ebiten.CursorPosition()

	hasInput := s.stage.Update(context)
	prevScrollY := s.scrollY
	prevDragging := s.isDragging

	_, wy := ebiten.Wheel()
	if wy != 0 {
		maxS := s.maxScroll()
		s.scrollY -= wy * 20
		s.scrollY = math.Max(0, math.Min(maxS, s.scrollY))
		hasInput = true
	}

	barX, barY, barW, barH := s.scrollBarBounds()

	if !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		s.isDragging = false
	}

	fmx, fmy := float32(mx), float32(my)
	overScroll := s.maxScroll() > 0 && fmx >= barX && fmx < barX+barW && fmy >= barY && fmy < barY+barH
	if overScroll || s.isDragging {
		context.Cursor = ebiten.CursorShapePointer
	}

	if s.isDragging {
		maxS := s.maxScroll()
		_, thumbH := s.thumbSize()
		trackH := float64(barH) - thumbH
		if trackH > 0 {
			relY := float64(my) - float64(barY) - thumbH/2
			s.scrollY = math.Max(0, math.Min(maxS, relY/trackH*maxS))
		}
	} else if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		if overScroll {
			thumbH, thumbY := s.thumbSize()
			s.isDragging = true
			if fmy < float32(thumbY) || fmy >= float32(thumbY+thumbH) {
				maxS := s.maxScroll()
				trackH := float64(barH) - thumbH
				if trackH > 0 {
					relY := float64(my) - float64(barY) - thumbH/2
					s.scrollY = math.Max(0, math.Min(maxS, relY/trackH*maxS))
				}
			}
		}
	}

	if s.scrollY != prevScrollY || s.isDragging != prevDragging {
		s.scrollDirty = true
		hasInput = true
	}

	s.power.Update(now, mx, my, hasInput)
	return nil
}

func (s *CreditsScene) MarkDirty() {
	s.frame.MarkDirty()
}

func (s *CreditsScene) Draw(screen *ebiten.Image, context *common.SceneContext) {
	if s.frame.IsDirty() {
		s.frame.Draw(screen, s.renderFrame)
		s.scrollDirty = false
		return
	}

	painted := s.stage.PaintPatch(s.frame.Image(), s.background)
	if s.scrollDirty {
		s.paintCardPatch(s.frame.Image())
		s.scrollDirty = false
		painted = true
	}
	if painted {
		screen.DrawImage(s.frame.Image(), nil)
	}
}

func (s *CreditsScene) renderFrame(dst *ebiten.Image) {
	dst.DrawImage(s.background, nil)
	s.stage.DrawAll(dst)
	s.drawCreditsContent(dst)
}

func (s *CreditsScene) paintCardPatch(dst *ebiten.Image) {
	if sub := common.SubImageClamped(s.background, s.cardRect); sub != nil {
		var op ebiten.DrawImageOptions
		op.GeoM.Translate(float64(sub.Bounds().Min.X), float64(sub.Bounds().Min.Y))
		dst.DrawImage(sub, &op)
	}
	s.drawCreditsContent(dst)
}

func (s *CreditsScene) drawCreditsContent(dst *ebiten.Image) {
	_, cardY, _, cardH := creditsCardRect()
	cx := common.ScreenWidth / 2
	minY := int(cardY + 28)
	maxY := int(cardY + cardH - 28)
	startY := int(cardY+44) - int(s.scrollY)
	for i, cl := range s.contentLines {
		y := startY + i*s.lineHeight
		if y < minY || y > maxY {
			continue
		}
		switch cl.kind {
		case creditTitle:
			s.title.SetAlign(etxt.Center)
			s.title.SetColor(common.TableInkDark)
			s.title.SetSize(26)
			s.title.Draw(dst, cl.text, cx, y)
		case creditSection:
			s.section.SetColor(common.TableInkScore)
			s.section.SetSize(16)
			s.section.Draw(dst, cl.text, cx, y)
		case creditItem:
			s.item.SetColor(common.TableInkDark)
			s.item.SetSize(14)
			s.item.Draw(dst, "• "+cl.text, cx, y)
		default:
			s.body.SetColor(common.TableInkScore)
			s.body.SetSize(15)
			s.body.Draw(dst, cl.text, cx, y)
		}
	}

	if s.maxScroll() > 0 {
		barX, barY, barW, barH := s.scrollBarBounds()
		thumbH, thumbY := s.thumbSize()

		common.DrawRoundedPanel(dst, barX, barY, barW, barH, barW/2, color.NRGBA{R: 59, G: 43, B: 35, A: 55}, 0, nil, false)
		topCol, botCol := common.TableGoldTop, common.TableGoldBot
		if s.isDragging {
			topCol = common.TableGoldLit
		}
		common.DrawGradientRoundedPanel(dst, barX, float32(thumbY), barW, float32(thumbH), barW/2, topCol, botCol, 1, common.TableGoldBorder, false)
	}
}
