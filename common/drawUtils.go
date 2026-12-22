package common

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// SubImageClamped returns the cropped sub-image for rect intersected with src's bounds,
// or nil if src is nil or the resulting rectangle is empty.
func SubImageClamped(src *ebiten.Image, rect image.Rectangle) *ebiten.Image {
	if src == nil {
		return nil
	}
	clamped := rect.Intersect(src.Bounds())
	if clamped.Empty() {
		return nil
	}
	sub, ok := src.SubImage(clamped).(*ebiten.Image)
	if !ok {
		return nil
	}
	return sub
}

func DrawShadowForPath(screen *ebiten.Image, x, y float64, path *vector.Path) {
	maxOffset := 2
	baseAlpha := 85
	for i := 1; i <= maxOffset; i++ {
		alpha := uint8(baseAlpha / i)
		offset := float64(i)
		shadowColor := color.RGBA{0, 0, 0, alpha}
		var newPath vector.Path
		op := &vector.AddPathOptions{}
		op.GeoM.Translate(x+offset, y+offset)
		newPath.AddPath(path, op)
		fillOpts := &vector.FillOptions{
			FillRule: vector.FillRuleEvenOdd,
		}
		drawOpts := &vector.DrawPathOptions{}
		drawOpts.AntiAlias = true
		drawOpts.ColorScale.ScaleWithColor(shadowColor)
		vector.FillPath(screen, &newPath, fillOpts, drawOpts)
	}
}

// RoundedRectPath builds a rounded rectangle vector path.
func RoundedRectPath(x, y, w, h, r float32) *vector.Path {
	if r <= 0 {
		p := &vector.Path{}
		p.MoveTo(x, y)
		p.LineTo(x+w, y)
		p.LineTo(x+w, y+h)
		p.LineTo(x, y+h)
		p.Close()
		return p
	}
	if r > w/2 {
		r = w / 2
	}
	if r > h/2 {
		r = h / 2
	}
	p := &vector.Path{}
	p.MoveTo(x+r, y)
	p.LineTo(x+w-r, y)
	p.ArcTo(x+w, y, x+w, y+r, r)
	p.LineTo(x+w, y+h-r)
	p.ArcTo(x+w, y+h, x+w-r, y+h, r)
	p.LineTo(x+r, y+h)
	p.ArcTo(x, y+h, x, y+h-r, r)
	p.LineTo(x, y+r)
	p.ArcTo(x, y, x+r, y, r)
	p.Close()
	return p
}

// DrawRoundedPanel draws a rounded rectangle panel with optional border and subtle shadow.
func DrawRoundedPanel(screen *ebiten.Image, x, y, w, h, r float32, bgColor color.Color, borderWidth float32, borderColor color.Color, hasShadow bool) {
	if hasShadow {
		DrawRoundedShadow(screen, x, y, w, h, r, ShadowColor, 0, 3)
	}
	path := RoundedRectPath(x, y, w, h, r)
	if bgColor != nil {
		FillPathWithColor(screen, path, 0, 0, getRGBA(bgColor), true)
	}
	if borderWidth > 0 && borderColor != nil {
		StrokePathWithColor(screen, path, 0, 0, borderWidth, getRGBA(borderColor), true)
	}
}

// DrawRoundedShadow draws a soft warm shadow behind a rounded rectangle.
func DrawRoundedShadow(screen *ebiten.Image, x, y, w, h, r float32, shadowColor color.Color, offsetX, offsetY float32) {
	shadow := getRGBA(shadowColor)
	for i := 0; i < 3; i++ {
		factor := 1.0 - float32(i)/3.0
		c := color.RGBA{
			R: uint8(float32(shadow.R) * factor),
			G: uint8(float32(shadow.G) * factor),
			B: uint8(float32(shadow.B) * factor),
			A: uint8(float32(shadow.A) * factor),
		}
		off := float32(i + 1)
		path := RoundedRectPath(x+offsetX+off*0.5, y+offsetY+off, w, h, r)
		FillPathWithColor(screen, path, 0, 0, c, true)
	}
}

// StarPath builds a 5-pointed star vector path centered at (cx, cy).
func StarPath(cx, cy, outerR, innerR float32) *vector.Path {
	p := &vector.Path{}
	for i := 0; i < 10; i++ {
		r := outerR
		if i%2 == 1 {
			r = innerR
		}
		angle := -math.Pi/2 + float64(i)*math.Pi/5
		x := cx + r*float32(math.Cos(angle))
		y := cy + r*float32(math.Sin(angle))
		if i == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
	p.Close()
	return p
}

// DrawStar draws a 5-pointed star with optional fill and border.
func DrawStar(screen *ebiten.Image, cx, cy, outerR, innerR float32, fillColor color.Color, borderWidth float32, borderColor color.Color) {
	path := StarPath(cx, cy, outerR, innerR)
	if fillColor != nil {
		FillPathWithColor(screen, path, 0, 0, getRGBA(fillColor), true)
	}
	if borderWidth > 0 && borderColor != nil {
		StrokePathWithColor(screen, path, 0, 0, borderWidth, getRGBA(borderColor), true)
	}
}

// DrawLinenBackground fills the screen with the warm linen tabletop color and subtle woven lines.
func DrawLinenBackground(target *ebiten.Image) {
	target.Fill(BackgroundColor)
	w := float32(target.Bounds().Dx())
	h := float32(target.Bounds().Dy())
	lineColor := color.RGBA{R: 120, G: 95, B: 70, A: 10}
	const step float32 = 24
	for x := step; x < w; x += step {
		vector.FillRect(target, x, 0, 1, h, lineColor, false)
	}
	for y := step; y < h; y += step {
		vector.FillRect(target, 0, y, w, 1, lineColor, false)
	}
}

// DrawWoodBackground fills target with the warm wooden tabletop background used in the game scene.
func DrawWoodBackground(target *ebiten.Image) {
	target.Fill(color.RGBA{R: 158, G: 111, B: 67, A: 255}) // #9E6F43
	w := float32(target.Bounds().Dx())
	h := float32(target.Bounds().Dy())
	lineColor := color.RGBA{R: 6, G: 3, B: 1, A: 16} // #5A3418
	const step float32 = 24
	for x := step; x < w; x += step {
		vector.FillRect(target, x, 0, 3, h, lineColor, false)
	}
}

// DrawSceneHeader draws a clean, flat oak header bar with a subtle bottom border.
func DrawSceneHeader(target *ebiten.Image, height float32) {
	w := float32(target.Bounds().Dx())
	vector.FillRect(target, 0, 0, w, height, HeaderColor, false)
	vector.FillRect(target, 0, height-1, w, 1, BorderColor, false)
}

// DrawPanel draws a rectangle panel with optional border
func DrawPanel(screen *ebiten.Image, x, y, w, h float32, bgColor color.Color, hasBorder bool, borderColor color.Color) {
	vector.FillRect(screen, x, y, w, h, bgColor, true)
	if hasBorder && borderColor != nil {
		vector.StrokeRect(screen, x, y, w, h, 1, borderColor, true)
	}
}

// DrawProgressBar draws a 3D beveled progress bar
func DrawProgressBar(screen *ebiten.Image, x, y, w, h float32, progress float32, bgColor, fillColor, borderColor color.Color) {
	bg := getRGBA(bgColor)
	fg := getRGBA(fillColor)

	// Drop shadow
	DrawSoftShadow(screen, x, y, w, h, color.RGBA{0, 0, 0, 60}, 2, 2)

	// Track background
	vector.FillRect(screen, x, y, w, h, bgColor, true)

	// Track inset bevel (recessed groove: dark top, light bottom)
	vector.FillRect(screen, x, y, w, 2, darkerColor(bg, 0.15), true)
	vector.FillRect(screen, x, y+h-2, w, 2, lighterColor(bg, 0.15), true)

	// Fill
	fillWidth := w * progress
	if fillWidth > 0 {
		vector.FillRect(screen, x, y, fillWidth, h, fillColor, true)

		// Fill raised bevel (light top/left, dark bottom/right)
		vector.FillRect(screen, x, y, fillWidth, 2, lighterColor(fg, 0.2), true)
		vector.FillRect(screen, x, y+h-2, fillWidth, 2, darkerColor(fg, 0.15), true)
		vector.FillRect(screen, x, y, 2, h, lighterColor(fg, 0.1), true)
	}

	// Border
	if borderColor != nil {
		vector.StrokeRect(screen, x, y, w, h, 1, borderColor, true)
	}
}

// DrawSoftShadow draws a softer, more diffuse shadow behind a rectangle
func DrawSoftShadow(screen *ebiten.Image, x, y, w, h float32, shadowColor color.Color, offsetX, offsetY float32) {
	shadow := getRGBA(shadowColor)
	for i := 0; i < 4; i++ {
		factor := 1.0 - float32(i)/4.0
		c := color.RGBA{
			R: uint8(float32(shadow.R) * factor),
			G: uint8(float32(shadow.G) * factor),
			B: uint8(float32(shadow.B) * factor),
			A: uint8(float32(shadow.A) * factor),
		}
		offset := float32(i + 1)
		vector.FillRect(screen, x+offsetX+offset, y+offsetY+offset, w, h, c, true)
	}
}

// LerpColor linearly interpolates between two RGBA colors with t in [0, 1].
func LerpColor(a, b color.RGBA, t float32) color.RGBA {
	if t <= 0 {
		return a
	}
	if t >= 1 {
		return b
	}
	return color.RGBA{
		R: uint8(float32(a.R) + (float32(b.R)-float32(a.R))*t),
		G: uint8(float32(a.G) + (float32(b.G)-float32(a.G))*t),
		B: uint8(float32(a.B) + (float32(b.B)-float32(a.B))*t),
		A: uint8(float32(a.A) + (float32(b.A)-float32(a.A))*t),
	}
}

// Helper to extract RGBA values from color.Color
func getRGBA(c color.Color) color.RGBA {
	r, g, b, a := c.RGBA()
	return color.RGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: uint8(a >> 8)}
}

func lighterColor(c color.RGBA, factor float32) color.RGBA {
	return color.RGBA{
		R: uint8(math.Min(255, float64(c.R)+(255-float64(c.R))*float64(factor))),
		G: uint8(math.Min(255, float64(c.G)+(255-float64(c.G))*float64(factor))),
		B: uint8(math.Min(255, float64(c.B)+(255-float64(c.B))*float64(factor))),
		A: c.A,
	}
}

func darkerColor(c color.RGBA, factor float32) color.RGBA {
	return color.RGBA{
		R: uint8(float32(c.R) * (1 - factor)),
		G: uint8(float32(c.G) * (1 - factor)),
		B: uint8(float32(c.B) * (1 - factor)),
		A: c.A,
	}
}
