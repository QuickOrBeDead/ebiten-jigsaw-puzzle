package game

import (
	"fmt"
	"image/color"
	"math"
	"time"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/common"
	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/puzzle"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/tinne26/etxt"
)

const progressBarH = 12

type GameScene struct {
	gameImage         *common.GameImage
	puzzle            *puzzle.Puzzle
	pictureName       string
	moves             int
	headerButtons     []*common.Button
	footerButtons     []*common.Button
	startTime         int64
	endTime           int64
	isPuzzleCompleted bool
	puzzleImage       *ebiten.Image
	showGhost         bool
	showImage         bool
	previewImage      *common.PreviewImage

	boardBg         *ebiten.Image
	frameCache      *ebiten.Image
	frameCacheValid bool

	lastInputTime  time.Time
	lastMouseX     int
	lastMouseY     int
	lastTimeUpdate int64
	elapsedTimeStr string

	ghostViewed bool
	hintsUsed   int32
	combo       int32
	score       int32

	text *common.TextRenderer
}

func NewGameScene(gameImage *common.GameImage) *GameScene {
	ebiten.SetScreenClearedEveryFrame(false)
	ebiten.SetVsyncEnabled(false)

	text := common.NewTextRenderer(common.RobotoBoldFontName, common.BodyTextColor, 40, etxt.Center)
	buttonOptions := []common.ButtonOptFunc{
		common.ButtonOption.WithFontColor(common.BodyTextColor),
		common.ButtonOption.WithFontSize(18),
	}

	boardBg := ebiten.NewImage(common.ScreenWidth, common.ScreenHeight)
	drawBackground(boardBg, gameImage.GetImage())

	hudImg := buildHUDFrameCache(text)
	hudImageOpt := &ebiten.DrawImageOptions{}
	hudImageOpt.GeoM.Translate(
		(float64(common.ScreenWidth)-float64(hudImg.Bounds().Dx()))/2,
		10,
	)
	boardBg.DrawImage(hudImg, hudImageOpt)

	s := &GameScene{
		gameImage:         gameImage,
		text:              text,
		pictureName:       gameImage.GetName(),
		startTime:         time.Now().Unix(),
		endTime:           0,
		lastInputTime:     time.Now(),
		boardBg:           boardBg,
		frameCache:        ebiten.NewImage(common.ScreenWidth, common.ScreenHeight),
		moves:             0,
		combo:             1,
		score:             0,
		ghostViewed:       false,
		hintsUsed:         0,
		showGhost:         false,
		showImage:         false,
		isPuzzleCompleted: false,
		headerButtons: []*common.Button{
			common.NewButton(
				common.ButtonTypeNormal, common.ButtonColorSecondary, common.ButtonSizeSmall,
				float32(common.ScreenWidth)-236, 18, "Restart",
				buttonOptions...,
			),
			common.NewButton(
				common.ButtonTypeNormal, common.ButtonColorSecondary, common.ButtonSizeSmall,
				float32(common.ScreenWidth)-124, 18, "Home",
				buttonOptions...,
			),
		},
		footerButtons: []*common.Button{
			common.NewButton(
				common.ButtonTypeToggle, common.ButtonColorSecondary, common.ButtonSizeSmall,
				24, 0, "Image",
				append(buttonOptions,
					common.ButtonOption.WithFontSize(16),
				)...,
			),
			common.NewButton(
				common.ButtonTypeToggle, common.ButtonColorSecondary, common.ButtonSizeSmall,
				136, 0, "Ghost",
				append(buttonOptions,
					common.ButtonOption.WithFontSize(16),
				)...,
			),
		},
	}

	return s
}

func (g *GameScene) Init() {
	margin := 10.
	image := g.gameImage.GetImage()

	previewImage := common.NewPreviewImage(
		image,
		18,
		0,
		0.5,
		common.PreviewImageOption.WithBGColor(common.SurfaceColor),
		common.PreviewImageOption.WithBorderColor(common.BorderColor))

	previewImage.Y = float64(common.ScreenHeight) - float64(previewImage.ScaledH) - 78 - margin

	pp := puzzle.NewPuzzlePicture(image)
	g.puzzleImage = pp.Image
	g.previewImage = previewImage
	g.puzzle = pp.CreatePuzzle(g.gameImage.GetPieceCount())
	g.isPuzzleCompleted = false
	g.showGhost = false
	g.showImage = false
	g.startTime = time.Now().Unix()
	g.endTime = 0
	g.lastInputTime = time.Now()
	g.moves = 0
	g.score = 0
	g.ghostViewed = false
	g.hintsUsed = 0

	g.resetCombo()

	for _, button := range g.footerButtons {
		button.Reset()
	}
}

func (g *GameScene) calculateFinalScore() {
	pieceCount := float64(g.puzzle.PieceCount)
	minMoves := pieceCount - 1
	efficiency := common.Clamp(1.0-((float64(g.moves)-minMoves)/(2.0*pieceCount)), 0.0, 1.0)
	completionBonus := int32((pieceCount * 25) + math.Round(pieceCount*20*efficiency))
	multiplier := 1.0
	if !g.ghostViewed {
		multiplier += 0.05
	}

	if g.hintsUsed == 0 {
		multiplier += 0.1
	}

	g.score = int32(math.Round(float64(g.score+completionBonus) * multiplier))
}

func (g *GameScene) incrementScore() {
	g.score += 50 * g.combo
}

func (g *GameScene) incrementCombo() {
	g.combo = min(g.combo+1, 8)
}

func (g *GameScene) resetCombo() {
	g.combo = 1
}

func (g *GameScene) incrementMoves() {
	if !g.isPuzzleCompleted {
		g.moves++
	}
}

func (g *GameScene) Update(context *common.SceneContext) error {
	now := time.Now()
	hasInput := false

	mx, my := ebiten.CursorPosition()

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		hasInput = true
		g.puzzle.SetPieceBeingDragged(mx, my)
	}

	if inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft) {
		hasInput = true
		groupsBefore := g.puzzle.GroupCount()
		g.puzzle.HandleDraggedPieceSnapping(mx, my)
		if g.puzzle.DropPuzzlePieces() {
			g.incrementMoves()
			if g.puzzle.GroupCount() < groupsBefore {
				g.incrementScore()
				g.incrementCombo()

				if common.AudioManager != nil {
					common.AudioManager.PlaySnap()
				}
			} else {
				g.resetCombo()

				if common.AudioManager != nil {
					common.AudioManager.PlayDrop()
				}
			}
		}
	}

	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		hasInput = true
		g.puzzle.MoveDraggedPiece(mx, my)
	}

	if mx != g.lastMouseX || my != g.lastMouseY {
		hasInput = true
		g.lastMouseX, g.lastMouseY = mx, my
	}

	if hasInput {
		g.lastInputTime = now
		g.frameCacheValid = false
		ebiten.SetTPS(60)
	} else if now.Sub(g.lastInputTime) > 2*time.Second {
		ebiten.SetTPS(1)
	}

	for _, button := range g.headerButtons {
		button.Update(context)
		if button.Clicked() {
			g.frameCacheValid = false
			switch button.Label {
			case "Home":
				context.SceneManager.SetScene("home")
			case "Restart":
				context.SceneManager.SetScene("game")
			}
		}
	}

	for _, button := range g.footerButtons {
		button.Update(context)
		if button.Clicked() {
			g.frameCacheValid = false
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

	if !g.isPuzzleCompleted {
		if g.puzzle.IsSolved() {
			g.isPuzzleCompleted = true
			g.endTime = now.Unix()

			g.calculateFinalScore()

			g.frameCacheValid = false
			if common.AudioManager != nil {
				common.AudioManager.PlayComplete()
			}
		} else if now.Unix() != g.lastTimeUpdate {
			g.lastTimeUpdate = now.Unix()
			g.elapsedTimeStr = formatDuration(now.Unix() - g.startTime)
			g.frameCacheValid = false
		}
	}

	return nil
}

func (g *GameScene) Draw(screen *ebiten.Image, context *common.SceneContext) {
	if g.frameCacheValid {
		return
	}
	g.renderFrame(g.frameCache)
	screen.DrawImage(g.frameCache, nil)
	g.frameCacheValid = true
}

func (g *GameScene) renderFrame(dst *ebiten.Image) {
	dst.DrawImage(g.boardBg, nil)

	if g.showGhost {
		opt := &ebiten.DrawImageOptions{}

		opt.ColorScale.Scale(1, 1, 1, 0.35)

		opt.GeoM.Translate(
			(float64(common.ScreenWidth)-float64(g.puzzleImage.Bounds().Dx()))/2,
			(float64(common.ScreenHeight)-float64(g.puzzleImage.Bounds().Dy()))/2,
		)
		dst.DrawImage(g.puzzleImage, opt)
	}

	g.puzzle.Draw(dst)

	g.drawHeader(dst)
	g.drawFooter(dst)
}

func (g *GameScene) drawHeader(screen *ebiten.Image) {
	// Top-left floating info pill
	const pillY float32 = 12
	const pillH float32 = 55
	const leftPillW float32 = 350
	hudTop := common.HudBackgroundColor
	hudBot := color.RGBA{R: 222, G: 214, B: 201, A: 235}
	common.DrawGradientRoundedPanel(screen, 16, pillY, leftPillW, pillH, 12, hudTop, hudBot, 1.5, common.BorderColor, true)

	g.text.SetColor(common.TitleColor)
	g.text.SetSize(20)
	g.text.SetAlign(etxt.Left)
	g.text.Draw(screen, g.pictureName, 34, int(math.Round(float64(pillY+pillH/2))))

	// Center jigsaw HUD dynamic content (frame is baked into boardBg at x=395, y=10)
	const hudX float32 = (common.ScreenWidth - 490) / 2
	const hudY float32 = 10

	wellValueColor := color.RGBA{R: 255, G: 248, B: 236, A: 255} // #FFF8EC
	wellComboColor := color.RGBA{R: 246, G: 195, B: 88, A: 255}  // #F6C358

	g.text.SetAlign(etxt.Right)
	g.text.SetSize(16)
	g.text.SetColor(wellValueColor)
	g.text.Draw(screen, g.getElapsedTime(), int(hudX+30+120-12), int(hudY+27))
	g.text.Draw(screen, fmt.Sprintf("%d", g.score), int(hudX+166+150-12), int(hudY+27))
	g.text.SetColor(wellComboColor)
	g.text.Draw(screen, fmt.Sprintf("x%d", g.combo), int(hudX+332+120-12), int(hudY+27))

	// Progress fill & 3 hanging star milestones
	pct := g.puzzle.GetCompletePercentage()
	const trackX = hudX + (490-330)/2 + 1
	const trackY = hudY + 46 + 10 + 1
	const trackW float32 = 328
	fillW := trackW * float32(pct) / 100.0
	if fillW > 0 {
		fillTop := color.RGBA{R: 76, G: 217, B: 100, A: 255} // #4CD964
		fillBot := color.RGBA{R: 36, G: 138, B: 61, A: 255}  // #248A3D
		common.DrawGradientRoundedPanel(screen, trackX, trackY, fillW, progressBarH, 4, fillTop, fillBot, 0, nil, false)
	}

	goldLit := color.RGBA{R: 255, G: 212, B: 71, A: 255}  // #FFD447
	goldDark := color.RGBA{R: 45, G: 33, B: 27, A: 255}   // #2D211B
	goldEdge := color.RGBA{R: 217, G: 146, B: 43, A: 255} // #D9922B
	for _, threshold := range []int{25, 60, 95} {
		sx := trackX + trackW*float32(threshold)/100.0
		sy := trackY + 19
		fill := goldDark
		if pct >= threshold {
			fill = goldLit
		}
		vector.FillRect(screen, sx-1, trackY+5, 2, 7, goldEdge, false)
		common.DrawStar(screen, sx, sy, 10, 4.5, fill, 1.5, goldEdge)
	}

	// Top-right floating action pill
	const rightPillW float32 = 236
	rightPillX := float32(common.ScreenWidth) - rightPillW - 16
	common.DrawGradientRoundedPanel(screen, rightPillX, pillY, rightPillW, pillH, 12, hudTop, hudBot, 1.5, common.BorderColor, true)

	for _, button := range g.headerButtons {
		button.Y = pillY + (pillH-button.Height())/2
		button.Draw(screen)
	}
}

func (g *GameScene) drawFooter(screen *ebiten.Image) {
	const pillH float32 = 55
	pillY := float32(common.ScreenHeight) - pillH - 12

	// Bottom-left floating toggle pill (Image / Ghost)
	const leftPillW float32 = 232
	hudTop := common.HudBackgroundColor
	hudBot := color.RGBA{R: 222, G: 214, B: 201, A: 235}
	common.DrawGradientRoundedPanel(screen, 16, pillY, leftPillW, pillH, 12, hudTop, hudBot, 1.5, common.BorderColor, true)

	for _, button := range g.footerButtons {
		button.Y = pillY + (pillH-button.Height())/2
		button.Draw(screen)
	}

	// Bottom-right floating stats pill
	const rightPillW float32 = 250
	rightPillX := float32(common.ScreenWidth) - rightPillW - 16
	common.DrawGradientRoundedPanel(screen, rightPillX, pillY, rightPillW, pillH, 12, hudTop, hudBot, 1.5, common.BorderColor, true)

	g.text.SetColor(common.MutedTextColor)
	g.text.SetSize(16)
	g.text.SetAlign(etxt.Center)
	g.text.Draw(
		screen,
		fmt.Sprintf("%d pieces  •  %d moves", g.puzzle.PieceCount, g.moves),
		int(rightPillX+rightPillW/2),
		int(pillY+pillH/2),
	)

	if g.isPuzzleCompleted {
		g.drawCompletionBanner(screen)
	}

	if g.showImage {
		g.previewImage.Draw(screen)
	}
}

func (g *GameScene) drawCompletionBanner(screen *ebiten.Image) {
	bannerW := float32(420)
	bannerH := float32(128)
	bannerX := (float32(common.ScreenWidth) - bannerW) / 2
	bannerY := float32(common.ScreenHeight)/2 - bannerH/2

	common.DrawRoundedShadow(screen, bannerX, bannerY, bannerW, bannerH, 16, common.ShadowColorDark, 0, 6)
	common.DrawRoundedPanel(screen, bannerX, bannerY, bannerW, bannerH, 16, common.SurfaceColor, 1.5, common.SuccessColor, false)

	g.text.SetColor(common.SuccessColor)
	g.text.SetSize(32)
	g.text.SetAlign(etxt.Center)
	g.text.DrawHorizontalCenter(screen, "Puzzle Completed!", int(bannerY)+44)

	elapsed := g.getElapsedTime()
	g.text.SetColor(common.BodyTextColor)
	g.text.SetSize(18)
	g.text.DrawHorizontalCenter(screen, fmt.Sprintf("Time: %s  •  Moves: %d", elapsed, g.moves), int(bannerY)+86)
}

func formatDuration(elapsed int64) string {
	days := elapsed / (24 * 3600)
	hours := (elapsed % (24 * 3600)) / 3600
	minutes := (elapsed % 3600) / 60
	seconds := elapsed % 60

	if days > 0 {
		return fmt.Sprintf("%d.%02d:%02d:%02d", days, hours, minutes, seconds)
	} else if hours > 0 {
		return fmt.Sprintf("%02d:%02d:%02d", hours, minutes, seconds)
	}
	return fmt.Sprintf("%02d:%02d", minutes, seconds)
}

func (g *GameScene) getElapsedTime() string {
	if g.isPuzzleCompleted {
		return formatDuration(g.endTime - g.startTime)
	}
	return g.elapsedTimeStr
}

func buildHUDFrameCache(text *common.TextRenderer) *ebiten.Image {
	const w, h = 490, 108
	img := ebiten.NewImage(w, h)

	goldTop := color.RGBA{R: 246, G: 195, B: 88, A: 255}         // #F6C358
	goldBottom := color.RGBA{R: 186, G: 116, B: 26, A: 255}      // #BA741A
	goldFill := color.RGBA{R: 217, G: 146, B: 43, A: 255}        // #D9922B
	goldBorder := color.RGBA{R: 122, G: 72, B: 16, A: 255}       // #7A4810
	wellTop := color.RGBA{R: 36, G: 26, B: 21, A: 255}           // #241A15
	wellBottom := color.RGBA{R: 59, G: 43, B: 35, A: 255}        // #3B2B23
	wellFill := color.RGBA{R: 45, G: 33, B: 27, A: 255}          // #2D211B
	wellLabelColor := color.RGBA{R: 217, G: 182, B: 132, A: 255} // #D9B684 - Muted warm gold ("TIME", "POINTS", "COMBO")

	// 1. Hanging progress tray
	const progressTrayW, progressTrayH = 340, 55
	const progressTrayX, progressTrayY = (w - progressTrayW) / 2, 50
	common.DrawGradientRoundedPanel(img, progressTrayX, progressTrayY, progressTrayW, progressTrayH, 10, goldFill, goldBottom, 1.5, goldBorder, true)

	// progress bar
	common.DrawGradientRoundedPanel(img, (w-(progressTrayW-10))/2, progressTrayY+10, progressTrayW-10, progressBarH, 8, wellTop, wellBottom, 1, goldBorder, false)

	// 2. Main bar + 3 dark inset wells
	const wellH = 30
	const timeX, timeW = 30, 120
	const scoreX, scoreW = 166, 150
	const comboX, comboW = 332, 120

	common.DrawGradientRoundedPanel(img, 15, 2, 460, 50, 23, goldTop, goldBottom, 1.5, goldBorder, true)
	common.DrawGradientRoundedPanel(img, timeX, 12, timeW, wellH, 16, wellTop, wellBottom, 1.5, goldBorder, false)   // Time
	common.DrawGradientRoundedPanel(img, scoreX, 12, scoreW, wellH, 16, wellTop, wellBottom, 1.5, goldBorder, false) // Score
	common.DrawGradientRoundedPanel(img, comboX, 12, comboW, wellH, 16, wellTop, wellBottom, 1.5, goldBorder, false) // Combo

	text.SetColor(wellLabelColor)
	text.SetSize(14)
	text.SetAlign(etxt.Left)

	text.Draw(img, "TIME", timeX+13, 27)
	text.Draw(img, "SCORE", scoreX+13, 27)
	text.Draw(img, "COMBO", comboX+13, 27)

	text.SetColor(wellFill)
	text.SetSize(22)
	text.SetAlign(etxt.Left)
	text.Draw(img, "•", timeX+timeW+4, 27)
	text.Draw(img, "•", scoreX+scoreW+4, 27)

	// Left & right circular jigsaw tabs
	tabLeft := &vector.Path{}
	tabLeft.Arc(18, 27, 5, 0, 2*math.Pi, vector.Clockwise)
	common.FillPathWithColor(img, tabLeft, 0, 0, goldFill, true)
	common.StrokePathWithColor(img, tabLeft, 0, 0, 2, goldBorder, true)

	tabRight := &vector.Path{}
	tabRight.Arc(w-18, 27, 5, 0, 2*math.Pi, vector.Clockwise)
	common.FillPathWithColor(img, tabRight, 0, 0, goldFill, true)
	common.StrokePathWithColor(img, tabRight, 0, 0, 2, goldBorder, true)

	return img
}

func drawBackground(target *ebiten.Image, puzzleImage *ebiten.Image) {
	target.Fill(color.RGBA{R: 158, G: 111, B: 67, A: 255}) // #9E6F43
	w := float32(target.Bounds().Dx())
	h := float32(target.Bounds().Dy())
	lineColor := color.RGBA{R: 6, G: 3, B: 1, A: 16} // #5A3418
	const step float32 = 24
	for x := step; x < w; x += step {
		vector.FillRect(target, x, 0, 3, h, lineColor, false)
	}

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
