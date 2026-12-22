package game

import (
	"image"
	"math"
	"time"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/common"
	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/piece"
	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/puzzle"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/tinne26/etxt"
)

type GameScene struct {
	gameImage         *common.GameImage
	puzzle            *puzzle.Puzzle
	pictureName       string
	moves             int
	headerButtons     []*common.Button
	footerButtons     []*common.Button
	completionButtons []*common.Button
	startTime         int64
	endTime           int64
	isPuzzleCompleted bool
	scoreSummary      scoreBreakdown
	compAnim          completionAnim
	nextPuzzle        *nextPuzzleInfo
	puzzleImage       *ebiten.Image
	showGhost         bool
	showImage         bool
	previewImage      *common.PreviewImage

	boardBg *ebiten.Image
	frame   common.CachedLayer
	hud     GameHUD
	stage   common.Stage

	onScore    common.Signal[int32]
	onCombo    common.Signal[int32]
	onElapsed  common.Signal[string]
	onProgress common.Signal[int]

	power          common.PowerController
	lastTickTime   time.Time
	lastTimeUpdate int64
	elapsedTimeStr string

	ghostTween    common.Tween
	ghostAlpha    float64
	flyingStars    []flyingStar
	flyingStarImg  *ebiten.Image
	compStarLitImg *ebiten.Image
	compStarDimImg *ebiten.Image
	compCardCache  *ebiten.Image

	ghostViewed bool
	hintsUsed   int32
	hintPair    [2]*piece.Piece
	hintUntil   time.Time
	combo       int32
	score       int32

	autoPlayStartX  int
	autoPlayStartY  int
	autoPlayTargetX int
	autoPlayTargetY int
	autoPlayActive     bool
	autoPlayPinned     bool
	boardRedraw        bool
	compBannerDirty    bool
	prevBoardDirtyRect image.Rectangle

	text *common.TextRenderer
}

func NewGameScene(gameImage *common.GameImage) *GameScene {
	ebiten.SetScreenClearedEveryFrame(false)
	ebiten.SetVsyncEnabled(true)

	text := common.NewTextRenderer(common.RobotoBoldFontName, common.TableInkDark, 40, etxt.Center)
	buttonOptions := []common.ButtonOptFunc{
		common.ButtonOption.WithFontColor(common.TableInkDark),
		common.ButtonOption.WithFontSize(17),
	}

	boardBg := createBackground(gameImage.GetImage(), text, gameImage.GetName())

	s := &GameScene{
		gameImage:         gameImage,
		text:              text,
		pictureName:       gameImage.GetName(),
		startTime:         time.Now().Unix(),
		endTime:     0,
		power:       common.NewPowerController(),
		boardBg:     boardBg,
		frame:             common.NewCachedLayer(0, 0, common.ScreenWidth, common.ScreenHeight),
		hud:               newGameHUD(text),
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
				common.ButtonTypeNormal, common.ButtonColorGold, common.ButtonSizeSmall,
				24, 18, "< Back",
				buttonOptions...,
			),
			common.NewButton(
				common.ButtonTypeNormal, common.ButtonColorSecondary, common.ButtonSizeSmall,
				float32(common.ScreenWidth)-130, 18, "Restart",
				buttonOptions...,
			),
		},
		footerButtons: []*common.Button{
			common.NewButton(
				common.ButtonTypeToggle, common.ButtonColorSecondary, common.ButtonSizeSmall,
				26, 0, "Image",
				append(buttonOptions,
					common.ButtonOption.WithFontSize(16),
				)...,
			),
			common.NewButton(
				common.ButtonTypeToggle, common.ButtonColorSecondary, common.ButtonSizeSmall,
				138, 0, "Ghost",
				append(buttonOptions,
					common.ButtonOption.WithFontSize(16),
				)...,
			),
			common.NewButton(
				common.ButtonTypeNormal, common.ButtonColorGold, common.ButtonSizeSmall,
				250, 0, "Hint",
				append(buttonOptions,
					common.ButtonOption.WithFontSize(16),
				)...,
			),
		},
		completionButtons: newCompletionButtons(buttonOptions),
	}

	const pillH float32 = 55
	const topPillY float32 = 12
	botPillY := float32(common.ScreenHeight) - pillH - 12

	s.onScore.Connect(s.hud.SetScore)
	s.onCombo.Connect(s.hud.SetCombo)
	s.onElapsed.Connect(s.hud.SetElapsed)
	s.onProgress.Connect(s.hud.SetProgress)

	for _, btn := range s.headerButtons {
		btn.Y = topPillY + (pillH-btn.Height())/2
		s.stage.Add(btn)
	}
	for _, btn := range s.footerButtons {
		btn.Y = botPillY + (pillH-btn.Height())/2
		s.stage.Add(btn)
	}
	s.hud.AddToStage(&s.stage)

	return s
}

func (g *GameScene) disposePuzzleResources() {
	if g.puzzle != nil {
		g.puzzle.Dispose()
		g.puzzle = nil
	}
	if g.puzzleImage != nil {
		g.puzzleImage.Deallocate()
		g.puzzleImage = nil
	}
	g.previewImage = nil
	if g.compCardCache != nil {
		g.compCardCache.Deallocate()
		g.compCardCache = nil
	}
}

func (g *GameScene) Init() {
	g.disposePuzzleResources()

	margin := 10.
	img := g.gameImage.GetImage()
	if img == nil {
		return
	}
	if name := g.gameImage.GetName(); name != g.pictureName {
		g.pictureName = name
		if g.boardBg != nil {
			g.boardBg.Deallocate()
		}
		g.boardBg = createBackground(img, g.text, g.pictureName)
	}

	previewImage := common.NewPreviewImage(
		img,
		18,
		0,
		0.5,
		common.PreviewImageOption.WithBGColor(common.TableParchTop),
		common.PreviewImageOption.WithBorderColor(common.TableGoldBorder))

	previewImage.Y = float64(common.ScreenHeight) - float64(previewImage.ScaledH) - 78 - margin

	pp := puzzle.NewPuzzlePicture(img)
	g.puzzleImage = pp.Image
	g.previewImage = previewImage
	g.puzzle = pp.CreatePuzzle(g.gameImage.GetPieceCount())
	g.hud.SetPieceCount(g.puzzle.PieceCount)
	g.isPuzzleCompleted = false
	g.nextPuzzle = nil
	g.showGhost = false
	g.ghostAlpha = 0
	g.ghostTween.Stop()
	g.showImage = false
	g.startTime = time.Now().Unix()
	g.endTime = 0
	g.lastTimeUpdate = g.startTime
	g.setElapsedTime(0)
	g.power.Reset()
	g.lastTickTime = time.Now()
	g.moves = 0
	g.setScore(0)
	g.ghostViewed = false
	g.hintsUsed = 0
	g.hintPair = [2]*piece.Piece{}
	g.hintUntil = time.Time{}
	g.flyingStars = nil
	g.prevBoardDirtyRect = image.Rectangle{}
	g.boardRedraw = false
	g.compBannerDirty = false
	g.onProgress.Emit(0)

	g.resetCombo()

	for _, button := range g.headerButtons {
		button.Reset()
	}
	for _, button := range g.footerButtons {
		button.Reset()
	}
	for _, button := range g.completionButtons {
		button.Reset()
	}
}

func (g *GameScene) Update(context *common.SceneContext) error {
	now := time.Now()
	if g.lastTickTime.IsZero() {
		g.lastTickTime = now
	}
	dt := now.Sub(g.lastTickTime).Seconds()
	g.lastTickTime = now
	mx, my := ebiten.CursorPosition()

	if g.isPuzzleCompleted {
		hasInput := g.updateCompletionButtons(context)
		if g.updateCompletionTweens(dt) {
			hasInput = true
			g.compBannerDirty = true
		}
		if g.hud.UpdateTweens(dt) {
			hasInput = true
		}
		if g.puzzle != nil && g.puzzle.UpdateTweens(dt) {
			hasInput = true
			g.boardRedraw = true
		} else if g.puzzle != nil && !g.puzzle.IsCacheValid() {
			g.frame.MarkDirty()
		}
		g.power.Update(now, mx, my, hasInput)
		return nil
	}

	stageChanged := g.stage.Update(context)
	clicked := g.handleButtonClicks(context)
	hasInput := stageChanged || clicked
	uiActive := clicked || g.isPointerOnButton()
	if g.updateBoard(mx, my, uiActive) {
		hasInput = true
	}
	if g.puzzle != nil && g.puzzle.UpdateTweens(dt) {
		hasInput = true
		g.boardRedraw = true
	} else if g.puzzle != nil && !g.puzzle.IsCacheValid() {
		g.boardRedraw = true
	}
	if g.ghostTween.Update(dt) {
		g.ghostAlpha = g.ghostTween.Value()
		hasInput = true
		g.frame.MarkDirty()
	}
	if g.hud.UpdateTweens(dt) {
		hasInput = true
	}
	if g.updateFlyingStars(dt) {
		hasInput = true
		g.boardRedraw = true
	}
	if g.updateHint(now) {
		hasInput = true
	}
	g.power.Update(now, mx, my, hasInput)
	g.updateProgress(now)
	return nil
}

func (g *GameScene) triggerHint() {
	if g.isPuzzleCompleted || g.puzzle == nil {
		return
	}
	now := time.Now()
	if !g.hintUntil.IsZero() && now.Before(g.hintUntil) {
		g.hintUntil = now.Add(4 * time.Second)
		g.frame.MarkDirty()
		return
	}
	a, b, ok := g.puzzle.FindHintPair()
	if !ok {
		return
	}
	g.puzzle.BringGroupToFront(a.GroupId)
	g.puzzle.BringGroupToFront(b.GroupId)
	g.hintPair = [2]*piece.Piece{a, b}
	g.hintUntil = now.Add(4 * time.Second)
	g.hintsUsed++
	g.resetCombo()
	g.frame.MarkDirty()
}

func (g *GameScene) updateHint(now time.Time) bool {
	if g.hintUntil.IsZero() {
		return false
	}
	if now.After(g.hintUntil) || g.hintPair[0] == nil || g.hintPair[1] == nil || g.hintPair[0].GroupId == g.hintPair[1].GroupId {
		g.hintPair = [2]*piece.Piece{}
		g.hintUntil = time.Time{}
		return false
	}
	return true
}

func (g *GameScene) MarkDirty() {
	g.frame.MarkDirty()
}

func (g *GameScene) Draw(screen *ebiten.Image, context *common.SceneContext) {
	if g.isPuzzleCompleted {
		frameDirty := g.frame.IsDirty()
		if g.boardRedraw || (g.puzzle != nil && (!g.puzzle.IsCacheValid() || g.puzzle.HasActiveDraw())) {
			g.frame.MarkDirty()
			frameDirty = true
		}
		if frameDirty {
			g.frame.Draw(screen, g.renderFrame)
			g.boardRedraw = false
			g.prevBoardDirtyRect = image.Rectangle{}
			g.compBannerDirty = true
		}
		if g.compBannerDirty {
			if !frameDirty {
				screen.DrawImage(g.frame.Image(), nil)
			}
			g.drawCompletionBanner(screen)
			g.compBannerDirty = false
		}
		return
	}

	if g.frame.IsDirty() {
		g.frame.Draw(screen, g.renderFrame)
		g.drawBoard(screen)
		g.prevBoardDirtyRect = g.drawActiveOverlays(screen)
		g.boardRedraw = false
		return
	}

	g.stage.PaintPatchTo(g.frame.Image(), g.boardBg, screen)
	restoreRect := g.prevBoardDirtyRect
	if g.puzzle != nil && !g.puzzle.IsCacheValid() {
		dirty := g.puzzle.UpdateStaticCache()
		if dirty.Empty() {
			screen.DrawImage(g.frame.Image(), nil)
			g.drawBoard(screen)
			g.prevBoardDirtyRect = g.drawActiveOverlays(screen)
			g.boardRedraw = false
			return
		}
		restoreRect = restoreRect.Union(dirty)
		g.boardRedraw = true
	}

	hintActive := !g.hintUntil.IsZero() && time.Now().Before(g.hintUntil)
	hasActive := g.puzzle != nil && g.puzzle.HasActiveDraw()
	if g.boardRedraw || hasActive || hintActive || len(g.flyingStars) > 0 || !restoreRect.Empty() {
		if !restoreRect.Empty() {
			var op ebiten.DrawImageOptions
			if sub := common.SubImageClamped(g.frame.Image(), restoreRect); sub != nil {
				op.GeoM.Translate(float64(sub.Bounds().Min.X), float64(sub.Bounds().Min.Y))
				screen.DrawImage(sub, &op)
			}
			if g.ghostAlpha > 0.005 && g.puzzleImage != nil {
				g.drawGhostPatch(screen, restoreRect)
			}
			if g.puzzle != nil && g.puzzle.CachedImage() != nil {
				if sub := common.SubImageClamped(g.puzzle.CachedImage(), restoreRect); sub != nil {
					op.GeoM.Reset()
					op.GeoM.Translate(float64(sub.Bounds().Min.X), float64(sub.Bounds().Min.Y))
					screen.DrawImage(sub, &op)
				}
			}
		}
		g.prevBoardDirtyRect = g.drawActiveOverlays(screen)
		g.boardRedraw = false
	}
}

func (g *GameScene) drawGhostPatch(screen *ebiten.Image, rect image.Rectangle) {
	gx := (common.ScreenWidth - g.puzzleImage.Bounds().Dx()) / 2
	gy := (common.ScreenHeight - g.puzzleImage.Bounds().Dy()) / 2
	localRect := rect.Sub(image.Pt(gx, gy))
	if sub := common.SubImageClamped(g.puzzleImage, localRect); sub != nil {
		var op ebiten.DrawImageOptions
		op.ColorScale.Scale(1, 1, 1, float32(g.ghostAlpha))
		op.GeoM.Translate(float64(gx+sub.Bounds().Min.X), float64(gy+sub.Bounds().Min.Y))
		screen.DrawImage(sub, &op)
	}
}

func (g *GameScene) drawActiveOverlays(screen *ebiten.Image) image.Rectangle {
	var dirty image.Rectangle
	if g.puzzle != nil {
		g.puzzle.DrawActive(screen)
		dirty = g.puzzle.ActiveDrawBounds()
	}
	if len(g.flyingStars) > 0 {
		dirty = dirty.Union(g.drawFlyingStars(screen))
	}
	if !g.hintUntil.IsZero() && time.Now().Before(g.hintUntil) {
		g.drawHintOverlay(screen)
		dirty = image.Rect(0, 0, common.ScreenWidth, common.ScreenHeight)
	}
	return dirty
}

func (g *GameScene) updateProgress(now time.Time) {
	if g.isPuzzleCompleted || g.puzzle == nil {
		return
	}

	if g.puzzle.IsSolved() {
		g.isPuzzleCompleted = true
		g.endTime = now.Unix()
		g.setElapsedTime(g.endTime - g.startTime)
		g.onProgress.Emit(100)
		g.calculateFinalScore()
		g.startCompletionTweens()
		g.loadNextPuzzle()
		g.frame.MarkDirty()
		if common.AudioManager != nil {
			common.AudioManager.PlayComplete()
		}
		return
	}

	if now.Unix() != g.lastTimeUpdate {
		g.lastTimeUpdate = now.Unix()
		g.setElapsedTime(now.Unix() - g.startTime)
	}
}

func (g *GameScene) renderFrame(dst *ebiten.Image) {
	dst.DrawImage(g.boardBg, nil)
	if g.isPuzzleCompleted {
		g.drawBoard(dst)
		if g.puzzle != nil {
			g.puzzle.DrawActive(dst)
		}
	}
	g.drawFooter(dst)
	g.stage.DrawAll(dst)
}

func (g *GameScene) calculateFinalScore() {
	pieceCount := float64(g.puzzle.PieceCount)
	minMoves := pieceCount - 1
	efficiency := common.Clamp(1.0-((float64(g.moves)-minMoves)/(2.0*pieceCount)), 0.0, 1.0)
	baseScore := int32(g.puzzle.PieceCount) * 50
	if g.score < baseScore {
		baseScore = g.score
	}
	comboBonus := g.score - baseScore
	completionBonus := int32(pieceCount * 25)
	efficiencyBonus := int32(math.Round(pieceCount * 20 * efficiency))
	subtotal := g.score + completionBonus + efficiencyBonus

	noGhost := !g.ghostViewed
	noHints := g.hintsUsed == 0
	multiplier := 1.0
	if noGhost {
		multiplier += 0.05
	}
	if noHints {
		multiplier += 0.1
	}

	finalScore := int32(math.Round(float64(subtotal) * multiplier))
	stars := starsForScore(g.puzzle.PieceCount, finalScore)
	g.scoreSummary = scoreBreakdown{
		baseScore:       baseScore,
		comboBonus:      comboBonus,
		completionBonus: completionBonus,
		efficiencyPct:   int(math.Round(efficiency * 100)),
		efficiencyBonus: efficiencyBonus,
		noGhost:         noGhost,
		noHints:         noHints,
		multiplier:      multiplier,
		multiplierBonus: finalScore - subtotal,
		finalScore:      finalScore,
		stars:           stars,
	}
	g.setScore(finalScore)
	common.RecordPuzzleComplete(g.gameImage.GetPuzzleKey(), finalScore, stars, g.endTime-g.startTime, g.moves)
}

func starThresholds(pieceCount int) (twoStar, threeStar int32) {
	switch {
	case pieceCount <= 60:
		return 10000, 20000
	case pieceCount <= 90:
		return 20000, 30000
	default:
		return 30000, 40000
	}
}

func starsForScore(pieceCount int, finalScore int32) int {
	twoStar, threeStar := starThresholds(pieceCount)
	if finalScore >= threeStar {
		return 3
	}
	if finalScore >= twoStar {
		return 2
	}
	return 1
}

func (g *GameScene) setScore(score int32) {
	g.score = score
	g.onScore.Emit(score)
}

func (g *GameScene) setCombo(combo int32) {
	g.combo = combo
	g.onCombo.Emit(combo)
}

func (g *GameScene) setElapsedTime(seconds int64) {
	g.elapsedTimeStr = common.FormatDuration(seconds)
	g.onElapsed.Emit(g.elapsedTimeStr)
}

func (g *GameScene) incrementScore(merges int) {
	g.setScore(g.score + 50*g.combo*int32(merges))
}

func (g *GameScene) incrementCombo(merges int) {
	g.setCombo(min(g.combo+int32(merges), 8))
}

func (g *GameScene) resetCombo() {
	g.setCombo(1)
}

func (g *GameScene) incrementMoves() {
	if !g.isPuzzleCompleted {
		g.moves++
	}
}

func (g *GameScene) getElapsedTime() string {
	return g.elapsedTimeStr
}
