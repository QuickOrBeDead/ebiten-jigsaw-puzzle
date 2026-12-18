package home

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/tinne26/etxt"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/common"
)

type loadStep struct {
	label string
	run   func(ctx *common.SceneContext)
}

// LoadingScene displays a startup progress indicator while initial resources
// and the home scene are prepared.
type LoadingScene struct {
	title      *common.TextRenderer
	steps      []loadStep
	stepIdx    int
	drawnOnce  bool
	done       bool
	backdrop   color.RGBA
}

func NewLoadingScene() *LoadingScene {
	ebiten.SetTPS(60)
	common.SetIdleMode(false)

	steps := []loadStep{
		{
			label: "Loading audio...",
			run: func(_ *common.SceneContext) {
				common.AudioManager = common.NewAudioManager()
			},
		},
		{
			label: "Baking tabletop...",
			run: func(_ *common.SceneContext) {
				common.Resources.BaseTabletopBackground()
			},
		},
		{
			label: "Preparing menu...",
			run: func(ctx *common.SceneContext) {
				ctx.SceneManager.PreloadScene("home")
			},
		},
		{
			label: "Preparing guide...",
			run: func(ctx *common.SceneContext) {
				ctx.SceneManager.PreloadScene("howToPlay")
			},
		},
		{
			label: "Preparing settings...",
			run: func(ctx *common.SceneContext) {
				ctx.SceneManager.PreloadScene("settings")
			},
		},
		{
			label: "Preparing credits...",
			run: func(ctx *common.SceneContext) {
				ctx.SceneManager.PreloadScene("credits")
			},
		},
		{
			label: "Preparing save slots...",
			run: func(ctx *common.SceneContext) {
				ctx.SceneManager.PreloadScene("saveSlots")
			},
		},
		{
			label: "Preparing gallery...",
			run: func(ctx *common.SceneContext) {
				ctx.SceneManager.PreloadScene("startGame")
			},
		},
	}

	return &LoadingScene{
		title:    common.NewTextRenderer(common.RobotoBoldFontName, common.TableInkDark, 24, etxt.Center),
		steps:    steps,
		backdrop: color.RGBA{R: 32, G: 20, B: 14, A: 255},
	}
}

func (l *LoadingScene) Update(context *common.SceneContext) error {
	if !l.drawnOnce {
		return nil
	}
	if l.done {
		context.SceneManager.SetScene("home")
		return nil
	}
	if l.stepIdx < len(l.steps) {
		l.steps[l.stepIdx].run(context)
		l.stepIdx++
	}
	if l.stepIdx >= len(l.steps) {
		l.done = true
	}
	return nil
}

func (l *LoadingScene) Draw(screen *ebiten.Image, _ *common.SceneContext) {
	l.drawnOnce = true
	screen.Fill(l.backdrop)

	const cardW float32 = 420
	const cardH float32 = 160
	cardX := (float32(common.ScreenWidth) - cardW) / 2
	cardY := (float32(common.ScreenHeight) - cardH) / 2

	common.DrawGradientRoundedPanel(screen, cardX, cardY, cardW, cardH, 16, common.TableParchTop, common.TableParchBot, 2.5, common.TableGoldBorder, true)

	l.title.SetAlign(etxt.Center)
	l.title.SetColor(common.TableInkDark)
	l.title.SetSize(24)
	l.title.Draw(screen, "Jigsaw Puzzle", common.ScreenWidth/2, int(cardY+42))

	label := "Starting..."
	if l.done {
		label = "Ready!"
	} else if l.stepIdx < len(l.steps) {
		label = l.steps[l.stepIdx].label
	}

	progress := float32(l.stepIdx) / float32(len(l.steps))
	if progress > 1 {
		progress = 1
	}

	// Progress bar well
	const barW float32 = 340
	const barH float32 = 22
	barX := (float32(common.ScreenWidth) - barW) / 2
	barY := cardY + 76
	common.DrawGradientRoundedPanel(screen, barX, barY, barW, barH, barH/2, common.TableWellTop, common.TableWellBot, 1.5, common.TableGoldBorder, false)

	if progress > 0 {
		fillW := (barW - 4) * progress
		if fillW < barH-4 {
			fillW = barH - 4
		}
		common.DrawGradientRoundedPanel(screen, barX+2, barY+2, fillW, barH-4, (barH-4)/2, common.TableGoldTop, common.TableGoldBot, 0, nil, false)
	}

	l.title.SetColor(common.TableInkScore)
	l.title.SetSize(14)
	l.title.Draw(screen, fmt.Sprintf("%s (%d%%)", label, int(progress*100)), common.ScreenWidth/2, int(barY+barH+24))
}
