package startGame

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg"
	"io"
	"io/fs"
	"math"
	"path"
	"sort"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/tinne26/etxt"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/assets"
	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/common"
)

type uploadedImageResult struct {
	name string
	img  *ebiten.Image
	err  error
}

type puzzleMeta struct {
	File       string `json:"file"`
	Name       string `json:"name"`
	Category   string `json:"category"`
	Difficulty string `json:"difficulty"`
}

type imageWithName struct {
	key        string
	image      *ebiten.Image
	name       string
	category   string
	difficulty string
}

type puzzleCard struct {
	key        string
	name       string
	category   string
	difficulty string
	globalIdx  int
	img        *ebiten.Image
	x, y, w, h float32
	hovered    bool
}

type StartGameScene struct {
	allCards   []*puzzleCard
	cards      []*puzzleCard
	keys       []string
	categories []string
	catIdx     int
	prevBtn    *common.Button
	nextBtn    *common.Button
	gameImage  *common.GameImage
	text       *common.TextRenderer
	backBtn    *common.Button
	background *ebiten.Image
}

var (
	psGoldTop    = color.RGBA{R: 246, G: 195, B: 88, A: 255}
	psGoldBorder = color.RGBA{R: 122, G: 72, B: 16, A: 255}
	psGoldLit    = color.RGBA{R: 255, G: 212, B: 71, A: 255}
	psWellTop    = color.RGBA{R: 36, G: 26, B: 21, A: 255}
	psWellBot    = color.RGBA{R: 59, G: 43, B: 35, A: 255}
	psLabelColor = color.RGBA{R: 217, G: 182, B: 132, A: 255}
	psValueColor = color.RGBA{R: 255, G: 248, B: 236, A: 255}
	psGreen      = color.RGBA{R: 76, G: 217, B: 100, A: 255}
	psGreenDark  = color.RGBA{R: 24, G: 92, B: 41, A: 255}
	psLockTint   = color.RGBA{R: 20, G: 13, B: 9, A: 125}
	psDarkStar   = color.RGBA{R: 28, G: 19, B: 15, A: 255}
)

func NewStartGameScene(gameImage *common.GameImage, context *common.SceneContext) *StartGameScene {
	images, err := loadImages(assets.Assets, "pictures")
	if err != nil {
		panic(err)
	}

	allCards := make([]*puzzleCard, 0, len(images))
	keys := make([]string, 0, len(images))
	for i, img := range images {
		allCards = append(allCards, &puzzleCard{
			key:        img.key,
			name:       img.name,
			category:   img.category,
			difficulty: img.difficulty,
			globalIdx:  i,
			img:        img.image,
		})
		keys = append(keys, img.key)
	}

	bg := ebiten.NewImage(common.ScreenWidth, common.ScreenHeight)
	common.DrawWoodBackground(bg)
	common.DrawSceneHeader(bg, 64)

	s := &StartGameScene{
		allCards:   allCards,
		keys:       keys,
		categories: []string{"nature", "animals", "art", "food"},
		gameImage:  gameImage,
		background: bg,
		text:       common.NewTextRenderer(common.RobotoBoldFontName, common.TitleColor, 30, etxt.Center),
		backBtn: common.NewButton(
			common.ButtonTypeNormal, common.ButtonColorSecondary, common.ButtonSizeSmall,
			20, 12, "Slots",
			common.ButtonOption.WithFontSize(18),
			common.ButtonOption.WithFontColor(common.BodyTextColor),
			common.ButtonOption.WithOnClick(func() {
				context.SceneManager.SetScene("saveSlots")
			}),
		),
		prevBtn: common.NewButton(
			common.ButtonTypeNormal, common.ButtonColorSecondary, common.ButtonSizeSmall,
			0, 74, "",
			common.ButtonOption.WithFontSize(15),
			common.ButtonOption.WithFontColor(common.BodyTextColor),
		),
		nextBtn: common.NewButton(
			common.ButtonTypeNormal, common.ButtonColorSecondary, common.ButtonSizeSmall,
			0, 74, "",
			common.ButtonOption.WithFontSize(15),
			common.ButtonOption.WithFontColor(common.BodyTextColor),
		),
	}

	s.nextBtn.X = float32(common.ScreenWidth) - 42 - s.nextBtn.Width()
	s.prevBtn.X = s.nextBtn.X - 10 - s.prevBtn.Width()
	s.prevBtn.OnClick = func() { s.setCategory(s.catIdx - 1) }
	s.nextBtn.OnClick = func() { s.setCategory(s.catIdx + 1) }

	s.setCategory(0)
	return s
}

func titleCase(s string) string {
	if s == "" {
		return ""
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func (s *StartGameScene) setCategory(idx int) {
	if idx < 0 || idx >= len(s.categories) {
		return
	}
	s.catIdx = idx
	cat := s.categories[idx]

	s.cards = s.cards[:0]
	for _, c := range s.allCards {
		if c.category == cat {
			c.hovered = false
			s.cards = append(s.cards, c)
		}
	}

	s.layoutGrid()

	if s.catIdx > 0 {
		s.prevBtn.Label = "< " + titleCase(s.categories[s.catIdx-1])
	}
	if s.catIdx+1 < len(s.categories) {
		s.nextBtn.Label = titleCase(s.categories[s.catIdx+1]) + " >"
	}
}

func (s *StartGameScene) layoutGrid() {
	numCards := len(s.cards)
	if numCards == 0 {
		return
	}

	const maxCols = 4
	cols := maxCols
	if cols > numCards {
		cols = numCards
	}
	rows := (numCards + cols - 1) / cols

	const sidePad float32 = 42
	const topY float32 = 128
	const bottomPad float32 = 28
	const gapX float32 = 20
	const gapY float32 = 18

	cardW := (float32(common.ScreenWidth) - 2*sidePad - float32(maxCols-1)*gapX) / float32(maxCols)
	cardH := float32(174)
	if rows <= 2 {
		availH := float32(common.ScreenHeight) - topY - bottomPad - float32(rows-1)*gapY
		cardH = min(float32(230), availH/float32(rows))
	} else {
		availH := float32(common.ScreenHeight) - topY - bottomPad - float32(rows-1)*gapY
		cardH = availH / float32(rows)
	}

	for i, c := range s.cards {
		col := i % maxCols
		row := i / maxCols
		c.x = sidePad + float32(col)*(cardW+gapX)
		c.y = topY + float32(row)*(cardH+gapY)
		c.w = cardW
		c.h = cardH
	}
}

func (s *StartGameScene) Init() {
	for _, c := range s.allCards {
		c.hovered = false
	}
}

func (s *StartGameScene) Update(context *common.SceneContext) error {
	s.backBtn.Update(context)
	if s.catIdx > 0 {
		s.prevBtn.Update(context)
	}
	if s.catIdx+1 < len(s.categories) {
		s.nextBtn.Update(context)
	}

	slot := common.ActiveSave()
	mx, my := ebiten.CursorPosition()
	clicked := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)

	for _, c := range s.cards {
		unlocked := slot.IsPuzzleUnlocked(c.globalIdx, s.keys)
		inCard := float32(mx) >= c.x && float32(mx) <= c.x+c.w && float32(my) >= c.y && float32(my) <= c.y+c.h
		c.hovered = unlocked && inCard
		if c.hovered {
			context.Cursor = ebiten.CursorShapePointer
			if clicked {
				pieceCount := common.DifficultyEasy.PieceCount()
				if slot != nil {
					pieceCount = slot.Difficulty.PieceCount()
				}
				s.gameImage.SetPuzzleKey(c.key)
				s.gameImage.SetPieceCount(pieceCount)
				s.gameImage.SetImage(c.name, c.img)
				context.SceneManager.SetScene("game")
				return nil
			}
		}
	}

	return nil
}

func (s *StartGameScene) Draw(screen *ebiten.Image, context *common.SceneContext) {
	screen.DrawImage(s.background, nil)

	const headerH float32 = 64
	s.backBtn.Draw(screen)

	slot := common.ActiveSave()
	title := "Select a Puzzle"
	if slot != nil {
		title = slot.Name
	}

	s.text.SetColor(common.TitleColor)
	s.text.SetSize(26)
	s.text.SetAlign(etxt.Left)
	s.text.Draw(screen, title, 146, 32)

	// Summary pill on the right
	if slot != nil {
		const pillW float32 = 430
		const pillH float32 = 38
		pillX := float32(common.ScreenWidth) - pillW - 20
		pillY := (headerH - pillH) / 2
		common.DrawGradientRoundedPanel(screen, pillX, pillY, pillW, pillH, pillH/2, psWellTop, psWellBot, 1.5, psGoldBorder, false)

		summary := fmt.Sprintf("%s • %d   |   %d/%d   |   Stars %d/%d   |   %d pts",
			slot.Difficulty.Label(),
			slot.Difficulty.PieceCount(),
			slot.CompletedCount(),
			len(s.allCards),
			slot.TotalStars(),
			len(s.allCards)*3,
			slot.TotalPoints(),
		)
		s.text.SetAlign(etxt.Center)
		s.text.SetColor(psGoldLit)
		s.text.SetSize(13)
		s.text.Draw(screen, summary, int(pillX+pillW/2), int(pillY+pillH/2))
	}

	// Category bar
	catLabel := fmt.Sprintf("%s (%d)", titleCase(s.categories[s.catIdx]), len(s.cards))
	s.text.SetColor(psValueColor)
	s.text.SetSize(22)
	s.text.SetAlign(etxt.Left)
	s.text.Draw(screen, catLabel, 42, 94)

	if s.catIdx > 0 {
		s.prevBtn.Draw(screen)
	}
	if s.catIdx+1 < len(s.categories) {
		s.nextBtn.Draw(screen)
	}

	if len(s.cards) == 0 {
		s.text.SetColor(common.MutedTextColor)
		s.text.SetSize(18)
		s.text.SetAlign(etxt.Center)
		s.text.DrawHorizontalCenter(screen, "No puzzles in this category yet.", 340)
		return
	}

	for _, c := range s.cards {
		unlocked := slot.IsPuzzleUnlocked(c.globalIdx, s.keys)
		var prog common.PuzzleProgress
		if slot != nil && slot.Puzzles != nil {
			prog = slot.Puzzles[c.key]
		}
		isCurrent := unlocked && !prog.Completed
		s.drawPuzzleCard(screen, c, unlocked, isCurrent, prog)
	}
}

func (s *StartGameScene) drawPuzzleCard(screen *ebiten.Image, c *puzzleCard, unlocked, isCurrent bool, prog common.PuzzleProgress) {
	border := psGoldBorder
	var bw float32 = 2
	if isCurrent || c.hovered {
		border = psGoldLit
		bw = 3
	}

	common.DrawGradientRoundedPanel(screen, c.x, c.y, c.w, c.h, 14, psWellBot, psWellTop, bw, border, true)

	// Thumbnail area (always render image so locked puzzles show through the transparent tint)
	const thumbPad float32 = 6
	const infoH float32 = 52
	thumbX := c.x + thumbPad
	thumbY := c.y + thumbPad
	thumbW := c.w - 2*thumbPad
	thumbH := c.h - infoH - thumbPad

	if c.img != nil {
		srcW := float64(c.img.Bounds().Dx())
		srcH := float64(c.img.Bounds().Dy())
		scale := math.Max(float64(thumbW)/srcW, float64(thumbH)/srcH)
		cropW := float64(thumbW) / scale
		cropH := float64(thumbH) / scale
		sx := int((srcW - cropW) / 2)
		sy := int((srcH - cropH) / 2)
		sub := c.img.SubImage(image.Rect(sx, sy, sx+int(cropW), sy+int(cropH))).(*ebiten.Image)

		var opt ebiten.DrawImageOptions
		opt.GeoM.Scale(float64(thumbW)/float64(sub.Bounds().Dx()), float64(thumbH)/float64(sub.Bounds().Dy()))
		opt.GeoM.Translate(float64(thumbX), float64(thumbY))
		if !unlocked {
			opt.ColorScale.Scale(0.7, 0.7, 0.7, 1)
		}
		screen.DrawImage(sub, &opt)
	}

	if !unlocked {
		vector.FillRect(screen, thumbX, thumbY, thumbW, thumbH, psLockTint, false)
		drawLockIcon(screen, thumbX+thumbW/2, thumbY+thumbH/2)
	}

	// # index badge
	common.DrawRoundedPanel(screen, thumbX+6, thumbY+6, 32, 20, 6, psWellTop, 1, psGoldBorder, false)
	s.text.SetAlign(etxt.Center)
	s.text.SetColor(psGoldTop)
	s.text.SetSize(11)
	s.text.Draw(screen, fmt.Sprintf("#%d", c.globalIdx+1), int(thumbX+22), int(thumbY+16))

	// Difficulty badge (bottom-left of thumbnail)
	s.drawDifficultyBadge(screen, c.difficulty, thumbX, thumbY, thumbH)

	if prog.Completed {
		common.DrawRoundedPanel(screen, thumbX+thumbW-28, thumbY+6, 22, 20, 10, psGreen, 0, nil, false)
		cx, cy := thumbX+thumbW-17, thumbY+16
		var check vector.Path
		check.MoveTo(cx-4.5, cy+0.5)
		check.LineTo(cx-1.5, cy+3.5)
		check.LineTo(cx+4.5, cy-3.5)
		common.StrokePathWithColor(screen, &check, 0, 0, 2.2, psGreenDark, true)
	} else if isCurrent {
		common.DrawRoundedPanel(screen, thumbX+thumbW-48, thumbY+thumbH-26, 42, 20, 6, psGoldTop, 0, nil, false)
		s.text.SetColor(psWellTop)
		s.text.SetSize(11)
		s.text.Draw(screen, "PLAY", int(thumbX+thumbW-27), int(thumbY+thumbH-16))
	}

	// Info strip
	infoY := c.y + c.h - infoH
	s.text.SetAlign(etxt.Left)
	s.text.SetSize(14)
	if unlocked {
		s.text.SetColor(psValueColor)
	} else {
		s.text.SetColor(psLabelColor)
	}
	s.text.Draw(screen, c.name, int(c.x+12), int(infoY+18))

	if !unlocked {
		s.text.SetColor(psLabelColor)
		s.text.SetSize(11)
		s.text.Draw(screen, fmt.Sprintf("Complete #%d to unlock", c.globalIdx), int(c.x+12), int(infoY+38))
		return
	}

	// Mini 3 stars
	starY := infoY + 38
	for si := 0; si < 3; si++ {
		fill := psDarkStar
		if si < prog.Stars {
			fill = psGoldLit
		}
		common.DrawStar(screen, c.x+18+float32(si)*17, starY, 7, 3.2, fill, 1, psGoldBorder)
	}

	s.text.SetAlign(etxt.Right)
	s.text.SetSize(12)
	if prog.Completed {
		s.text.SetColor(psGoldLit)
		s.text.Draw(screen, fmt.Sprintf("%d pts", prog.BestScore), int(c.x+c.w-12), int(starY))
	} else {
		s.text.SetColor(psGreen)
		s.text.Draw(screen, "Unlocked", int(c.x+c.w-12), int(starY))
	}
}

func (s *StartGameScene) drawDifficultyBadge(screen *ebiten.Image, difficulty string, thumbX, thumbY, thumbH float32) {
	if difficulty == "" {
		return
	}

	badgeColor := common.SuccessColor
	badgeW := float32(48)
	switch difficulty {
	case "medium":
		badgeColor = common.WarningColor
		badgeW = 66
	case "hard":
		badgeColor = common.ErrorColor
		badgeW = 48
	}

	const badgeH float32 = 20
	bx := thumbX + 6
	by := thumbY + thumbH - badgeH - 6

	common.DrawRoundedPanel(screen, bx, by, badgeW, badgeH, 6, badgeColor, 0, nil, false)
	s.text.SetColor(common.PrimaryTextColor)
	s.text.SetSize(11)
	s.text.SetAlign(etxt.Center)
	s.text.Draw(screen, strings.ToUpper(difficulty), int(bx+badgeW/2), int(by+badgeH/2))
}

func drawLockIcon(dst *ebiten.Image, cx, cy float32) {
	// Shackle arc
	var shackle vector.Path
	shackle.Arc(cx, cy-6, 9, math.Pi, 2*math.Pi, vector.Clockwise)
	common.StrokePathWithColor(dst, &shackle, 0, 0, 3, psValueColor, true)
	// Lock body
	common.DrawRoundedPanel(dst, cx-12, cy-4, 24, 18, 4, psGoldTop, 1.5, psGoldBorder, false)
	// Keyhole
	vector.FillRect(dst, cx-2, cy+2, 4, 6, psWellTop, false)
}

func categoryRank(cat string) int {
	switch cat {
	case "nature":
		return 0
	case "animals":
		return 1
	case "art":
		return 2
	case "food":
		return 3
	default:
		return 4
	}
}

func difficultyRank(diff string) int {
	switch diff {
	case "easy":
		return 0
	case "medium":
		return 1
	case "hard":
		return 2
	default:
		return 3
	}
}

func loadImages(fsys fs.FS, dir string) ([]*imageWithName, error) {
	manifestData, err := fs.ReadFile(fsys, path.Join(dir, "puzzles.json"))
	if err != nil {
		return nil, err
	}

	var entries []puzzleMeta
	if err := json.Unmarshal(manifestData, &entries); err != nil {
		return nil, err
	}

	sort.SliceStable(entries, func(i, j int) bool {
		ci, cj := categoryRank(entries[i].Category), categoryRank(entries[j].Category)
		if ci != cj {
			return ci < cj
		}
		di, dj := difficultyRank(entries[i].Difficulty), difficultyRank(entries[j].Difficulty)
		if di != dj {
			return di < dj
		}
		return entries[i].Name < entries[j].Name
	})

	images := make([]*imageWithName, 0, len(entries))
	for _, entry := range entries {
		img, err := loadJpegImageFromFS(fsys, path.Join(dir, entry.File))
		if err != nil {
			return nil, err
		}
		images = append(images, &imageWithName{
			key:        entry.File,
			image:      img,
			name:       entry.Name,
			category:   entry.Category,
			difficulty: entry.Difficulty,
		})
	}
	return images, nil
}

func loadJpegImageFromFS(fsys fs.FS, path string) (*ebiten.Image, error) {
	file, err := fsys.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	return decodeImage(file)
}

func decodeImage(r io.Reader) (*ebiten.Image, error) {
	img, _, err := image.Decode(r)
	if err != nil {
		return nil, err
	}
	return ebiten.NewImageFromImage(img), nil
}
