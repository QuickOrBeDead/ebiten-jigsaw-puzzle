package common

import (
	"image"
	"image/color"
	_ "image/png"
	"math"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/assets"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/tinne26/etxt"
)

const (
	TableMatX float32 = 152
	TableMatY float32 = 76
	TableMatW float32 = float32(ScreenWidth) - 2*TableMatX
	TableMatH float32 = float32(ScreenHeight) - TableMatY - 22
)

var (
	TableGoldTop    = color.RGBA{R: 246, G: 195, B: 88, A: 255}
	TableGoldBot    = color.RGBA{R: 186, G: 116, B: 26, A: 255}
	TableGoldFill   = color.RGBA{R: 217, G: 146, B: 43, A: 255}
	TableGoldBorder = color.RGBA{R: 122, G: 72, B: 16, A: 255}
	TableGoldLit    = color.RGBA{R: 255, G: 212, B: 71, A: 255}
	TableWellTop    = color.RGBA{R: 36, G: 26, B: 21, A: 255}
	TableWellBot    = color.RGBA{R: 59, G: 43, B: 35, A: 255}
	TableParchTop   = color.RGBA{R: 247, G: 236, B: 218, A: 255}
	TableParchBot   = color.RGBA{R: 231, G: 214, B: 186, A: 255}
	TableInkDark    = color.RGBA{R: 45, G: 33, B: 27, A: 255}
	TableInkScore   = color.RGBA{R: 110, G: 65, B: 20, A: 255}
	TableLabelColor = color.RGBA{R: 217, G: 182, B: 132, A: 255}
	TableValueColor = color.RGBA{R: 255, G: 248, B: 236, A: 255}
	TableMatBg      = color.RGBA{R: 45, G: 27, B: 15, A: 80}
	TableMatBorder  = color.RGBA{R: 217, G: 168, B: 102, A: 150}
	TableMatStitch  = color.RGBA{R: 217, G: 182, B: 132, A: 75}
)

// TabletopProps specifies the 4 feathered prop assets placed on the left/right walnut margins.
type TabletopProps struct {
	TopLeft  string
	BotLeft  string
	TopRight string
	BotRight string
}

// BuildTabletopBackground renders the warm walnut table, evening lamplight pool,
// feathered side props, loose wooden jigsaw pieces, and stitched felt mat.
func BuildTabletopBackground(props TabletopProps, matX, matY, matW, matH float32, drawTopPiece bool) *ebiten.Image {
	bg := ebiten.NewImage(ScreenWidth, ScreenHeight)
	DrawWoodBackground(bg)

	// Evening lamplight center glow + rolled-back corner vignette + subtle outer edge fade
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
				t := 1.0 - d/0.72
				t = t * t
				r, g, b = 255, 220, 150
				a = uint8(82 * t)
			} else {
				t := math.Min(1.0, (d-0.72)/0.65)
				t = t * t
				r, g, b = 18, 9, 4
				a = uint8(195 * t)
			}

			edgeX := math.Max(0, (ex-0.76)/0.24)
			edgeY := math.Max(0, (ey-0.84)/0.16)
			edgeT := math.Max(edgeX*edgeX, edgeY*edgeY)
			if edgeT > 0 {
				edgeA := uint8(150 * edgeT)
				if edgeA > a {
					r, g, b, a = 20, 11, 5, edgeA
				}
			}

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
	lightOpt.GeoM.Scale(float64(ScreenWidth)/lw, float64(ScreenHeight)/lh)
	lightOpt.Filter = ebiten.FilterLinear
	bg.DrawImage(ebLight, &lightOpt)
	ebLight.Deallocate()

	drawTableProp(bg, props.TopLeft, -4, 155, 160)
	drawTableProp(bg, props.BotLeft, -4, float64(ScreenHeight)-172, 160)
	drawTableProp(bg, props.TopRight, float64(ScreenWidth)-156, 155, 160)
	drawTableProp(bg, props.BotRight, float64(ScreenWidth)-156, float64(ScreenHeight)-172, 160)

	// Loose wooden jigsaw pieces on the table
	drawTableLoosePiece(bg, 72, 345, -0.30, TableGoldFill, TableGoldBorder)
	drawTableLoosePiece(bg, float32(ScreenWidth)-72, 345, 0.36, color.RGBA{R: 85, G: 140, B: 89, A: 255}, color.RGBA{R: 38, G: 77, B: 41, A: 255})
	if drawTopPiece {
		drawTableLoosePiece(bg, 598, 34, 0.20, TableGoldTop, TableGoldBorder)
	}

	DrawTableMat(bg, matX, matY, matW, matH)
	return bg
}

// DrawTableMat renders the stitched felt tabletop mat.
func DrawTableMat(dst *ebiten.Image, x, y, w, h float32) {
	DrawRoundedPanel(dst, x, y, w, h, 18, TableMatBg, 2, TableMatBorder, false)
	DrawDashedRoundedRect(dst, x+6, y+6, w-12, h-12, 13, TableMatStitch)
}

// DrawBrassRivet renders a small brass rivet circle.
func DrawBrassRivet(dst *ebiten.Image, cx, cy, r float32) {
	var p vector.Path
	p.Arc(cx, cy, r, 0, 2*math.Pi, vector.Clockwise)
	FillPathWithColor(dst, &p, 0, 0, TableGoldFill, true)
	StrokePathWithColor(dst, &p, 0, 0, 1.2, TableGoldBorder, true)
}

// DrawTitlePill renders a dark espresso pill with brass rivets and gold centered title text.
func DrawTitlePill(screen *ebiten.Image, tr *TextRenderer, title string, centerX, y, w, h float32) {
	x := centerX - w/2
	DrawGradientRoundedPanel(screen, x, y, w, h, h/2, TableWellBot, TableWellTop, 2, TableGoldBorder, true)
	DrawBrassRivet(screen, x+16, y+h/2, 3.5)
	DrawBrassRivet(screen, x+w-16, y+h/2, 3.5)

	tr.SetAlign(etxt.Center)
	tr.SetColor(TableGoldLit)
	tr.SetSize(20)
	tr.Draw(screen, title, int(centerX), int(y+h/2))
}

func drawTableProp(dst *ebiten.Image, assetPath string, x, y, size float64) {
	if assetPath == "" {
		return
	}
	f, err := assets.Assets.Open(assetPath)
	if err != nil {
		return
	}
	defer f.Close()
	raw, _, err := image.Decode(f)
	if err != nil {
		return
	}
	img := ebiten.NewImageFromImage(raw)
	defer img.Deallocate()
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(size/float64(img.Bounds().Dx()), size/float64(img.Bounds().Dy()))
	op.GeoM.Translate(x, y)
	op.Filter = ebiten.FilterLinear
	dst.DrawImage(img, &op)
}

func drawTableLoosePiece(dst *ebiten.Image, cx, cy, angle float32, fill, border color.RGBA) {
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

	tmp := ebiten.NewImage(56, 56)
	FillPathWithColor(tmp, &p, 28, 28, fill, true)
	StrokePathWithColor(tmp, &p, 28, 28, 1.8, border, true)

	var op ebiten.DrawImageOptions
	op.GeoM.Translate(-28, -28)
	op.GeoM.Rotate(float64(angle))
	op.GeoM.Translate(float64(cx), float64(cy))
	op.Filter = ebiten.FilterLinear
	dst.DrawImage(tmp, &op)
	tmp.Deallocate()
}

// DrawDashedRoundedRect strokes a dashed rounded rectangle.
func DrawDashedRoundedRect(dst *ebiten.Image, x, y, w, h, r float32, col color.Color) {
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
			StrokePathWithColor(dst, &p, 0, 0, 1, rgba, true)
		}
	}
}
