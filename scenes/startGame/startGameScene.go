package startGame

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"io/fs"
	"math"
	"path"
	"sort"
	"strconv"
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
	tapeImg    *ebiten.Image
}

const (
	galMatX float32 = 152
	galMatY float32 = 76
	galMatW float32 = float32(common.ScreenWidth) - 2*galMatX
	galMatH float32 = float32(common.ScreenHeight) - galMatY - 22
)

var (
	psGoldTop    = color.RGBA{R: 246, G: 195, B: 88, A: 255}
	psGoldBot    = color.RGBA{R: 186, G: 116, B: 26, A: 255}
	psGoldFill   = color.RGBA{R: 217, G: 146, B: 43, A: 255}
	psGoldBorder = color.RGBA{R: 122, G: 72, B: 16, A: 255}
	psGoldLit    = color.RGBA{R: 255, G: 212, B: 71, A: 255}
	psWellTop    = color.RGBA{R: 36, G: 26, B: 21, A: 255}
	psWellBot    = color.RGBA{R: 59, G: 43, B: 35, A: 255}
	psPillTop    = color.RGBA{R: 245, G: 233, B: 212, A: 255}
	psPillBot    = color.RGBA{R: 223, G: 208, B: 182, A: 255}
	psLabelColor = color.RGBA{R: 217, G: 182, B: 132, A: 255}
	psValueColor = color.RGBA{R: 255, G: 248, B: 236, A: 255}
	psParchTop   = color.RGBA{R: 247, G: 236, B: 218, A: 255}
	psParchBot   = color.RGBA{R: 231, G: 214, B: 186, A: 255}
	psInkDark    = color.RGBA{R: 45, G: 33, B: 27, A: 255}
	psInkScore   = color.RGBA{R: 110, G: 65, B: 20, A: 255}
	psStarWarm   = color.RGBA{R: 217, G: 146, B: 43, A: 255}
	psStarOff    = color.RGBA{R: 191, G: 169, B: 137, A: 255}
	psTapeColor  = color.RGBA{R: 246, G: 215, B: 148, A: 225}
	psTapeBorder = color.RGBA{R: 122, G: 72, B: 16, A: 95}
	psGreenText  = color.RGBA{R: 33, G: 122, B: 55, A: 255}
	psLockTint   = color.RGBA{R: 20, G: 13, B: 9, A: 130}
	psThumbScrim = color.RGBA{R: 16, G: 11, B: 8, A: 125}
	psMatBg      = color.RGBA{R: 45, G: 27, B: 15, A: 80}
	psMatBorder  = color.RGBA{R: 217, G: 168, B: 102, A: 150}
	psMatStitch  = color.RGBA{R: 217, G: 182, B: 132, A: 75}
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

	bg := buildGalleryBackground()

	tapeImg := ebiten.NewImage(59, 18)
	common.DrawRoundedPanel(tapeImg, 2, 2, 55, 14, 2, color.RGBA{R: 246, G: 215, B: 148, A: 195}, 1, color.RGBA{R: 122, G: 72, B: 16, A: 75}, false)

	s := &StartGameScene{
		allCards:   allCards,
		keys:       keys,
		categories: []string{"nature", "animals", "art", "food"},
		gameImage:  gameImage,
		background: bg,
		tapeImg:    tapeImg,
		text:       common.NewTextRenderer(common.RobotoBoldFontName, common.TitleColor, 30, etxt.Center),
		backBtn: common.NewButton(
			common.ButtonTypeNormal, common.ButtonColorGold, common.ButtonSizeSmall,
			galMatX+8, 12, "< Home",
			common.ButtonOption.WithFontSize(17),
			common.ButtonOption.WithFontColor(psInkDark),
			common.ButtonOption.WithOnClick(func() {
				context.SceneManager.SetScene("home")
			}),
		),
		prevBtn: common.NewButton(
			common.ButtonTypeNormal, common.ButtonColorGold, common.ButtonSizeSmall,
			0, galMatY+14, "",
			common.ButtonOption.WithFontSize(15),
			common.ButtonOption.WithFontColor(psInkDark),
		),
		nextBtn: common.NewButton(
			common.ButtonTypeNormal, common.ButtonColorGold, common.ButtonSizeSmall,
			0, galMatY+14, "",
			common.ButtonOption.WithFontSize(15),
			common.ButtonOption.WithFontColor(psInkDark),
		),
	}

	s.nextBtn.X = galMatX + galMatW - 18 - s.nextBtn.Width()
	s.prevBtn.X = s.nextBtn.X - 10 - s.prevBtn.Width()
	s.prevBtn.OnClick = func() { s.setCategory(s.catIdx - 1) }
	s.nextBtn.OnClick = func() { s.setCategory(s.catIdx + 1) }

	s.setCategory(0)
	return s
}

func buildGalleryBackground() *ebiten.Image {
	bg := ebiten.NewImage(common.ScreenWidth, common.ScreenHeight)
	common.DrawWoodBackground(bg)

	// Evening lamplight center glow + rolled-back corner vignette + subtle top/bottom/left/right edge fade
	const lw, lh = 160, 90
	lightImg := image.NewRGBA(image.Rect(0, 0, lw, lh))
	for y := 0; y < lh; y++ {
		ny := (float64(y)/float64(lh) - 0.45) / 0.55
		ey := math.Abs(float64(y)/float64(lh)-0.5) * 2.0
		for x := 0; x < lw; x++ {
			nx := (float64(x)/float64(lw) - 0.50) / 0.55
			ex := math.Abs(float64(x)/float64(lw)-0.5) * 2.0
			d := math.Hypot(nx, ny)
			var r, g, b, a uint8
			if d < 0.72 {
				// Warm honey-amber center glow
				t := 1.0 - d/0.72
				t = t * t
				r, g, b = 255, 220, 150
				a = uint8(82 * t)
			} else {
				// Rolled-back corner vignette
				t := math.Min(1.0, (d-0.72)/0.65)
				t = t * t
				r, g, b = 18, 9, 4
				a = uint8(195 * t)
			}

			// Extra darkness along top, bottom, left, and right outer edges
			edgeX := math.Max(0, (ex-0.76)/0.24)
			edgeY := math.Max(0, (ey-0.84)/0.16)
			edgeT := math.Max(edgeX*edgeX, edgeY*edgeY)
			if edgeT > 0 {
				edgeA := uint8(150 * edgeT)
				if edgeA > a {
					r, g, b, a = 20, 11, 5, edgeA
				}
			}

			// Premultiply alpha
			af := float64(a) / 255.0
			lightImg.SetRGBA(x, y, color.RGBA{
				R: uint8(float64(r) * af),
				G: uint8(float64(g) * af),
				B: uint8(float64(b) * af),
				A: a,
			})
		}
	}
	ebLight := ebiten.NewImageFromImage(lightImg)
	var lightOpt ebiten.DrawImageOptions
	lightOpt.GeoM.Scale(float64(common.ScreenWidth)/lw, float64(common.ScreenHeight)/lh)
	lightOpt.Filter = ebiten.FilterLinear
	bg.DrawImage(ebLight, &lightOpt)
	ebLight.Deallocate()

	// Feathered tabletop props on the dark-walnut side margins
	drawProp(bg, "props/prop_cookies.png", -4, 155, 160)
	drawProp(bg, "props/prop_coffee.png", -4, float64(common.ScreenHeight)-172, 160)
	drawProp(bg, "props/prop_box.png", float64(common.ScreenWidth)-156, 155, 160)
	drawProp(bg, "props/prop_candle.png", float64(common.ScreenWidth)-156, float64(common.ScreenHeight)-172, 160)

	// Loose wooden jigsaw pieces on the table
	drawLoosePiece(bg, 72, 345, -0.30, psGoldFill, psGoldBorder)
	drawLoosePiece(bg, float32(common.ScreenWidth)-72, 345, 0.36, color.RGBA{R: 85, G: 140, B: 89, A: 255}, color.RGBA{R: 38, G: 77, B: 41, A: 255})
	drawLoosePiece(bg, 598, 34, 0.20, psGoldTop, psGoldBorder)

	// Stitched felt tabletop mat framing the puzzle gallery
	common.DrawRoundedPanel(bg, galMatX, galMatY, galMatW, galMatH, 18, psMatBg, 2, psMatBorder, false)
	drawDashedRoundedRect(bg, galMatX+6, galMatY+6, galMatW-12, galMatH-12, 13, psMatStitch)

	return bg
}

func drawProp(dst *ebiten.Image, assetPath string, x, y, size float64) {
	f, err := assets.Assets.Open(assetPath)
	if err != nil {
		return
	}
	defer f.Close()
	img, err := decodeImage(f)
	if err != nil {
		return
	}
	defer img.Deallocate()
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(size/float64(img.Bounds().Dx()), size/float64(img.Bounds().Dy()))
	op.GeoM.Translate(x, y)
	op.Filter = ebiten.FilterLinear
	dst.DrawImage(img, &op)
}

func drawLoosePiece(dst *ebiten.Image, cx, cy, angle float32, fill, border color.RGBA) {
	const s float32 = 16
	var p vector.Path
	p.MoveTo(-s, -s)
	p.LineTo(-4, -s)
	p.CubicTo(-4, -s-8, 4, -s-8, 4, -s)
	p.LineTo(s, -s)
	p.LineTo(s, -4)
	p.CubicTo(s+8, -4, s+8, 4, s, 4)
	p.LineTo(s, s)
	p.LineTo(-s, s)
	p.LineTo(-s, 4)
	p.CubicTo(-s+7, 4, -s+7, -4, -s, -4)
	p.Close()

	// Rotate & translate into a small temp image
	tmp := ebiten.NewImage(56, 56)
	var m ebiten.GeoM
	m.Rotate(float64(angle))
	m.Translate(28, 28)

	var tp vector.Path
	// Transform vertices via DrawImage of unrotated piece
	common.FillPathWithColor(tmp, &p, 28, 28, fill, true)
	common.StrokePathWithColor(tmp, &p, 28, 28, 1.8, border, true)
	_ = tp

	var op ebiten.DrawImageOptions
	op.GeoM.Translate(-28, -28)
	op.GeoM.Rotate(float64(angle))
	op.GeoM.Translate(float64(cx), float64(cy))
	op.Filter = ebiten.FilterLinear
	dst.DrawImage(tmp, &op)
	tmp.Deallocate()
	_ = m
}

func drawDashedRoundedRect(dst *ebiten.Image, x, y, w, h, r float32, col color.Color) {
	const dash float32 = 8
	const gap float32 = 6
	for px := x + r; px < x+w-r; px += dash + gap {
		end := min(px+dash, x+w-r)
		vector.StrokeLine(dst, px, y, end, y, 1, col, false)
		vector.StrokeLine(dst, px, y+h, end, y+h, 1, col, false)
	}
	for py := y + r; py < y+h-r; py += dash + gap {
		end := min(py+dash, y+h-r)
		vector.StrokeLine(dst, x, py, x, end, 1, col, false)
		vector.StrokeLine(dst, x+w, py, x+w, end, 1, col, false)
	}

	// Dashed corner arcs
	rgba := color.RGBAModel.Convert(col).(color.RGBA)
	type corner struct {
		cx, cy, startAngle float32
	}
	corners := [4]corner{
		{x + r, y + r, math.Pi},
		{x + w - r, y + r, 1.5 * math.Pi},
		{x + w - r, y + h - r, 0},
		{x + r, y + h - r, 0.5 * math.Pi},
	}
	const arcStep = 0.28
	for _, c := range corners {
		for a := float32(0); a < math.Pi/2; a += arcStep * 1.6 {
			end := min(a+arcStep, math.Pi/2)
			var p vector.Path
			p.Arc(c.cx, c.cy, r, c.startAngle+a, c.startAngle+end, vector.Clockwise)
			common.StrokePathWithColor(dst, &p, 0, 0, 1, rgba, true)
		}
	}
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

	const padX float32 = 18
	const topY float32 = galMatY + 68
	const bottomPad float32 = 40
	const gapX float32 = 16
	const gapY float32 = 16

	cardW := (galMatW - 2*padX - float32(maxCols-1)*gapX) / float32(maxCols)
	availH := float32(common.ScreenHeight) - topY - bottomPad - float32(rows-1)*gapY
	cardH := availH / float32(rows)
	if rows <= 2 {
		cardH = min(float32(215), cardH)
	}

	for i, c := range s.cards {
		col := i % maxCols
		row := i / maxCols
		c.x = galMatX + padX + float32(col)*(cardW+gapX)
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

	slot := common.ActiveSave()
	s.drawTopHUD(screen, slot)
	s.drawCategoryBar(screen)

	if len(s.cards) == 0 {
		common.DrawGradientRoundedPanel(screen, float32(common.ScreenWidth)/2-180, 340, 360, 56, 14, psWellTop, psWellBot, 2, psGoldBorder, true)
		s.text.SetColor(psLabelColor)
		s.text.SetSize(18)
		s.text.SetAlign(etxt.Center)
		s.text.Draw(screen, "No puzzles in this category yet.", common.ScreenWidth/2, 368)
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

func (s *StartGameScene) drawTopHUD(screen *ebiten.Image, slot *common.SaveSlot) {
	const hudY float32 = 12
	const hudH float32 = 55

	// Left floating info pill
	title := "Select a Puzzle"
	diffLabel := ""
	leftW := float32(310)
	if slot != nil {
		title = slot.Name
		diffLabel = fmt.Sprintf("%s • %d pcs", slot.Difficulty.Label(), slot.Difficulty.PieceCount())
		leftW = 416
	}
	common.DrawGradientRoundedPanel(screen, galMatX, hudY, leftW, hudH, 12, psPillTop, psPillBot, 1.5, psGoldBorder, true)
	s.backBtn.Y = hudY + (hudH-s.backBtn.Height())/2
	s.backBtn.Draw(screen)

	titleX := int(galMatX + 8 + s.backBtn.Width() + 14)
	titleY := int(math.Round(float64(hudY + hudH/2)))
	s.text.SetColor(psInkDark)
	s.text.SetSize(20)
	s.text.SetAlign(etxt.Left)
	s.text.Draw(screen, title, titleX, titleY)

	if diffLabel != "" {
		const chipW float32 = 124
		const chipH float32 = 28
		chipX := galMatX + leftW - chipW - 12
		chipY := hudY + (hudH-chipH)/2
		common.DrawGradientRoundedPanel(screen, chipX, chipY, chipW, chipH, chipH/2, psWellTop, psWellBot, 1.5, psGoldBorder, false)
		s.text.SetAlign(etxt.Center)
		s.text.SetColor(psGoldTop)
		s.text.SetSize(12)
		s.text.Draw(screen, diffLabel, int(chipX+chipW/2), int(chipY+chipH/2))
	}

	// Right golden stats capsule with brass rivets
	if slot == nil {
		return
	}
	const capW float32 = 500
	capX := galMatX + galMatW - capW
	common.DrawGradientRoundedPanel(screen, capX, hudY, capW, hudH, hudH/2, psGoldTop, psGoldBot, 2, psGoldBorder, true)
	drawBrassRivet(screen, capX+10, hudY+hudH/2, 3.5)
	drawBrassRivet(screen, capX+capW-10, hudY+hudH/2, 3.5)

	const wellH float32 = 34
	wellY := hudY + (hudH-wellH)/2
	const wellGap float32 = 7
	const padX float32 = 20

	w1 := float32(142)
	w2 := float32(144)
	w3 := capW - 2*padX - w1 - w2 - 2*wellGap
	x1 := capX + padX
	x2 := x1 + w1 + wellGap
	x3 := x2 + w2 + wellGap

	common.DrawGradientRoundedPanel(screen, x1, wellY, w1, wellH, wellH/2, psWellTop, psWellBot, 1.5, psGoldBorder, false)
	common.DrawGradientRoundedPanel(screen, x2, wellY, w2, wellH, wellH/2, psWellTop, psWellBot, 1.5, psGoldBorder, false)
	common.DrawGradientRoundedPanel(screen, x3, wellY, w3, wellH, wellH/2, psWellTop, psWellBot, 1.5, psGoldBorder, false)

	midY := int(wellY + wellH/2)
	const wellPad float32 = 12

	// PROGRESS
	s.text.SetAlign(etxt.Left)
	s.text.SetColor(psLabelColor)
	s.text.SetSize(10)
	s.text.Draw(screen, "PROGRESS", int(x1+wellPad), midY)
	s.text.SetAlign(etxt.Right)
	s.text.SetColor(psValueColor)
	s.text.SetSize(13)
	s.text.Draw(screen, fmt.Sprintf("%d/%d", slot.CompletedCount(), len(s.allCards)), int(x1+w1-wellPad), midY)

	// STARS
	s.text.SetAlign(etxt.Left)
	s.text.SetColor(psLabelColor)
	s.text.SetSize(10)
	s.text.Draw(screen, "STARS", int(x2+wellPad), midY)
	s.text.SetAlign(etxt.Right)
	s.text.SetColor(psGoldLit)
	s.text.SetSize(13)
	s.text.Draw(screen, fmt.Sprintf("%d/%d", slot.TotalStars(), len(s.allCards)*3), int(x2+w2-wellPad), midY)
	common.DrawStar(screen, x2+w2-wellPad-48, wellY+wellH/2, 6.5, 3, psGoldLit, 1, psGoldBorder)

	// SCORE
	s.text.SetAlign(etxt.Left)
	s.text.SetColor(psLabelColor)
	s.text.SetSize(10)
	s.text.Draw(screen, "SCORE", int(x3+wellPad), midY)
	s.text.SetAlign(etxt.Right)
	s.text.SetColor(psGoldLit)
	s.text.SetSize(13)
	s.text.Draw(screen, formatPoints(slot.TotalPoints()), int(x3+w3-wellPad), midY)
}

func (s *StartGameScene) drawCategoryBar(screen *ebiten.Image) {
	catLabel := fmt.Sprintf("%s (%d)", titleCase(s.categories[s.catIdx]), len(s.cards))
	const pillX float32 = galMatX + 18
	const pillY float32 = galMatY + 14
	const pillW float32 = 176
	const pillH float32 = 38
	common.DrawGradientRoundedPanel(screen, pillX, pillY, pillW, pillH, 12, psWellTop, psWellBot, 1.5, psGoldBorder, true)
	drawBrassRivet(screen, pillX+12, pillY+pillH/2, 3)
	drawBrassRivet(screen, pillX+pillW-12, pillY+pillH/2, 3)

	s.text.SetColor(psValueColor)
	s.text.SetSize(17)
	s.text.SetAlign(etxt.Center)
	s.text.Draw(screen, catLabel, int(pillX+pillW/2), int(pillY+pillH/2))

	if s.catIdx > 0 {
		s.prevBtn.Draw(screen)
	}
	if s.catIdx+1 < len(s.categories) {
		s.nextBtn.Draw(screen)
	}
}

func (s *StartGameScene) drawPuzzleCard(screen *ebiten.Image, c *puzzleCard, unlocked, isCurrent bool, prog common.PuzzleProgress) {
	border := psGoldBorder
	var bw float32 = 2
	topCol, botCol := psParchTop, psParchBot
	if !unlocked {
		topCol, botCol = psWellBot, psWellTop
		border = color.RGBA{R: 92, G: 58, B: 20, A: 255}
	}
	if isCurrent || c.hovered {
		border = psGoldLit
		bw = 3
	}

	common.DrawGradientRoundedPanel(screen, c.x, c.y, c.w, c.h, 13, topCol, botCol, bw, border, true)

	// Thumbnail area
	const thumbPad float32 = 6
	const infoH float32 = 46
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
			opt.ColorScale.Scale(0.65, 0.65, 0.65, 1)
		}
		screen.DrawImage(sub, &opt)
	}

	if !unlocked {
		vector.FillRect(screen, thumbX, thumbY, thumbW, thumbH, psLockTint, false)
		drawLockMedallion(screen, thumbX+thumbW/2, thumbY+thumbH/2)
	} else {
		vector.FillRect(screen, thumbX, thumbY+thumbH-24, thumbW, 24, psThumbScrim, false)
		// Slightly crooked, semi-transparent masking-tape tab at top center
		var tapeOpt ebiten.DrawImageOptions
		tapeOpt.GeoM.Translate(-29.5, -9)
		tapeOpt.GeoM.Rotate(-0.045)
		tapeOpt.GeoM.Translate(float64(c.x+c.w/2), float64(c.y))
		tapeOpt.Filter = ebiten.FilterLinear
		screen.DrawImage(s.tapeImg, &tapeOpt)
	}

	// # index badge
	common.DrawRoundedPanel(screen, thumbX+5, thumbY+5, 30, 18, 5, psWellTop, 1, psGoldBorder, false)
	s.text.SetAlign(etxt.Center)
	s.text.SetColor(psGoldTop)
	s.text.SetSize(10)
	s.text.Draw(screen, fmt.Sprintf("#%d", c.globalIdx+1), int(thumbX+20), int(thumbY+14))

	// Difficulty badge
	s.drawDifficultyBadge(screen, c.difficulty, thumbX, thumbY, thumbH)

	if prog.Completed {
		drawWaxSeal(screen, thumbX+thumbW-16, thumbY+15)
	} else if isCurrent {
		common.DrawGradientRoundedPanel(screen, thumbX+thumbW-60, thumbY+thumbH-22, 55, 18, 5, psGoldLit, psGoldBot, 1, psGoldBorder, false)
		s.text.SetColor(psInkDark)
		s.text.SetSize(10)
		s.text.Draw(screen, "NEXT UP", int(thumbX+thumbW-32), int(thumbY+thumbH-13))
	}

	// Info strip
	infoY := c.y + c.h - infoH
	s.text.SetAlign(etxt.Left)
	s.text.SetSize(13)
	if unlocked {
		s.text.SetColor(psInkDark)
	} else {
		s.text.SetColor(psLabelColor)
	}
	s.text.Draw(screen, c.name, int(c.x+10), int(infoY+16))

	if !unlocked {
		s.text.SetColor(psLabelColor)
		s.text.SetSize(10)
		s.text.Draw(screen, fmt.Sprintf("Complete #%d to unlock", c.globalIdx), int(c.x+10), int(infoY+34))
		return
	}

	starY := infoY + 34
	for si := 0; si < 3; si++ {
		fill := psStarOff
		if si < prog.Stars {
			fill = psStarWarm
		}
		common.DrawStar(screen, c.x+16+float32(si)*15, starY, 6.5, 3, fill, 1, psGoldBorder)
	}

	s.text.SetAlign(etxt.Right)
	s.text.SetSize(11)
	if prog.Completed {
		s.text.SetColor(psInkScore)
		s.text.Draw(screen, formatPoints(prog.BestScore)+" pts", int(c.x+c.w-10), int(starY))
	} else {
		s.text.SetColor(psGreenText)
		s.text.Draw(screen, "Play Now", int(c.x+c.w-10), int(starY))
	}
}

func drawWaxSeal(dst *ebiten.Image, cx, cy float32) {
	var ring vector.Path
	ring.Arc(cx, cy, 10, 0, 2*math.Pi, vector.Clockwise)
	common.FillPathWithColor(dst, &ring, 0, 0, psGoldLit, true)
	common.StrokePathWithColor(dst, &ring, 0, 0, 1.5, psGoldBorder, true)

	var check vector.Path
	check.MoveTo(cx-4, cy+0.5)
	check.LineTo(cx-1, cy+3.5)
	check.LineTo(cx+4.5, cy-3.5)
	common.StrokePathWithColor(dst, &check, 0, 0, 2, psInkDark, true)
}

func drawBrassRivet(dst *ebiten.Image, cx, cy, r float32) {
	var p vector.Path
	p.Arc(cx, cy, r, 0, 2*math.Pi, vector.Clockwise)
	common.FillPathWithColor(dst, &p, 0, 0, psGoldFill, true)
	common.StrokePathWithColor(dst, &p, 0, 0, 1.2, psGoldBorder, true)
}

func (s *StartGameScene) drawDifficultyBadge(screen *ebiten.Image, difficulty string, thumbX, thumbY, thumbH float32) {
	if difficulty == "" {
		return
	}

	badgeColor := common.SuccessColor
	badgeW := float32(44)
	switch difficulty {
	case "medium":
		badgeColor = common.WarningColor
		badgeW = 60
	case "hard":
		badgeColor = common.ErrorColor
		badgeW = 44
	}

	const badgeH float32 = 18
	bx := thumbX + 5
	by := thumbY + thumbH - badgeH - 4

	common.DrawRoundedPanel(screen, bx, by, badgeW, badgeH, 5, badgeColor, 0, nil, false)
	s.text.SetColor(common.PrimaryTextColor)
	s.text.SetSize(10)
	s.text.SetAlign(etxt.Center)
	s.text.Draw(screen, strings.ToUpper(difficulty), int(bx+badgeW/2), int(by+badgeH/2))
}

func drawLockMedallion(dst *ebiten.Image, cx, cy float32) {
	var ring vector.Path
	ring.Arc(cx, cy, 18, 0, 2*math.Pi, vector.Clockwise)
	common.FillPathWithColor(dst, &ring, 0, 0, color.RGBA{R: 36, G: 26, B: 21, A: 215}, true)
	common.StrokePathWithColor(dst, &ring, 0, 0, 2, psGoldTop, true)

	var shackle vector.Path
	shackle.Arc(cx, cy-4.5, 6, math.Pi, 2*math.Pi, vector.Clockwise)
	common.StrokePathWithColor(dst, &shackle, 0, 0, 2.2, psValueColor, true)
	common.DrawRoundedPanel(dst, cx-8, cy-2.5, 16, 12, 3, psGoldTop, 1, psGoldBorder, false)
	vector.FillRect(dst, cx-1.5, cy+1, 3, 4, psWellTop, false)
}

func formatPoints(v int32) string {
	s := strconv.FormatInt(int64(v), 10)
	if len(s) <= 3 {
		return s
	}
	n := len(s)
	out := make([]byte, 0, n+(n-1)/3)
	for i := 0; i < n; i++ {
		if i > 0 && (n-i)%3 == 0 {
			out = append(out, ',')
		}
		out = append(out, s[i])
	}
	return string(out)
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
