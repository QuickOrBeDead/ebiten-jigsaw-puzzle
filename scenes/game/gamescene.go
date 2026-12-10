package game

import (
	"fmt"
	"math"
	"time"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/common"
	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/puzzle"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/tinne26/etxt"
)

type GameScene struct {
	gameImage         *common.GameImage
	puzzle            *puzzle.Puzzle
	headerHeight      float32
	footerHeight      float32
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

const footerHeight = 56

func NewGameScene(gameImage *common.GameImage) *GameScene {
	ebiten.SetScreenClearedEveryFrame(false)
	ebiten.SetVsyncEnabled(false)

	text := common.NewTextRenderer(common.RobotoBoldFontName, common.BodyTextColor, 40, etxt.Center)
	buttonOptions := []common.ButtonOptFunc{
		common.ButtonOption.WithFontColor(common.BodyTextColor),
		common.ButtonOption.WithFontSize(18),
	}

	boardBg := ebiten.NewImage(common.ScreenWidth, common.ScreenHeight)
	common.DrawLinenBackground(boardBg)

	s := &GameScene{
		gameImage:         gameImage,
		text:              text,
		headerHeight:      64,
		footerHeight:      footerHeight,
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

	// Subtle tabletop mat framing the target puzzle area
	if g.puzzleImage != nil {
		pw := float32(g.puzzleImage.Bounds().Dx())
		ph := float32(g.puzzleImage.Bounds().Dy())
		px := (float32(common.ScreenWidth) - pw) / 2
		py := (float32(common.ScreenHeight) - ph) / 2
		common.DrawRoundedPanel(dst, px-8, py-8, pw+16, ph+16, 12, common.HeaderColor, true, common.BorderColor)
	}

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
	const pillH float32 = 52
	const leftPillW float32 = 430
	common.DrawRoundedShadow(screen, 16, pillY, leftPillW, pillH, 12, common.ShadowColor, 0, 3)
	common.DrawRoundedPanel(screen, 16, pillY, leftPillW, pillH, 12, common.HudBackgroundColor, true, common.BorderColor)

	g.text.SetColor(common.TitleColor)
	g.text.SetSize(20)
	g.text.SetAlign(etxt.Left)
	g.text.Draw(screen, g.pictureName, 34, int(pillY+pillH/2))

	g.text.SetColor(common.MutedTextColor)
	g.text.SetSize(16)
	g.text.SetAlign(etxt.Right)
	pct := g.puzzle.GetCompletePercentage()
	g.text.Draw(screen, fmt.Sprintf("%d%%  •  %s", pct, g.getElapsedTime()), int(16+leftPillW-18), int(pillY+pillH/2))

	// Top-right floating action pill
	const rightPillW float32 = 236
	rightPillX := float32(common.ScreenWidth) - rightPillW - 16
	common.DrawRoundedShadow(screen, rightPillX, pillY, rightPillW, pillH, 12, common.ShadowColor, 0, 3)
	common.DrawRoundedPanel(screen, rightPillX, pillY, rightPillW, pillH, 12, common.HudBackgroundColor, true, common.BorderColor)

	for _, button := range g.headerButtons {
		button.Y = pillY + (pillH-button.Height())/2
		button.Draw(screen)
	}
}

func (g *GameScene) drawFooter(screen *ebiten.Image) {
	const pillH float32 = 52
	pillY := float32(common.ScreenHeight) - pillH - 12

	// Bottom-left floating toggle pill (Image / Ghost)
	const leftPillW float32 = 232
	common.DrawRoundedShadow(screen, 16, pillY, leftPillW, pillH, 12, common.ShadowColor, 0, 3)
	common.DrawRoundedPanel(screen, 16, pillY, leftPillW, pillH, 12, common.HudBackgroundColor, true, common.BorderColor)

	for _, button := range g.footerButtons {
		button.Y = pillY + (pillH-button.Height())/2
		button.Draw(screen)
	}

	// Bottom-right floating stats pill
	const rightPillW float32 = 250
	rightPillX := float32(common.ScreenWidth) - rightPillW - 16
	common.DrawRoundedShadow(screen, rightPillX, pillY, rightPillW, pillH, 12, common.ShadowColor, 0, 3)
	common.DrawRoundedPanel(screen, rightPillX, pillY, rightPillW, pillH, 12, common.HudBackgroundColor, true, common.BorderColor)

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
	common.DrawRoundedPanel(screen, bannerX, bannerY, bannerW, bannerH, 16, common.SurfaceColor, true, common.SuccessColor)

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
