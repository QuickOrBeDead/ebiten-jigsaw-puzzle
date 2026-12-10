package common

import (
	"image/color"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
)

const gradientPanelShaderSrc string = `
//kage:unit pixels
package main

var Origin vec2
var Size vec2
var Radius float
var TopColor vec4
var BottomColor vec4
var BorderWidth float
var BorderColor vec4

func Fragment(dstPos vec4, srcPos vec2, color vec4) vec4 {
	p := (dstPos.xy - imageDstOrigin()) - Origin
	half := Size * 0.5
	q := abs(p-half) - (half - vec2(Radius))
	dist := length(max(q, vec2(0.0))) + min(max(q.x, q.y), 0.0) - Radius

	outerAlpha := 1.0 - smoothstep(-0.75, 0.75, dist)
	if outerAlpha < 0.004 {
		return vec4(0.0)
	}

	t := clamp(p.y/max(Size.y, 1.0), 0.0, 1.0)
	fill := mix(TopColor, BottomColor, t)

	if BorderWidth > 0.0 {
		innerAlpha := 1.0 - smoothstep(-0.75, 0.75, dist+BorderWidth)
		return mix(BorderColor, fill, innerAlpha) * outerAlpha
	}
	return fill * outerAlpha
}
`

var (
	gradientPanelShader     *ebiten.Shader
	gradientPanelShaderOnce sync.Once
)

func initGradientPanelShader() {
	gradientPanelShaderOnce.Do(func() {
		var err error
		gradientPanelShader, err = ebiten.NewShader([]byte(gradientPanelShaderSrc))
		if err != nil {
			panic(err)
		}
	})
}

func colorToPremulVec4(c color.Color) []float32 {
	if c == nil {
		return []float32{0, 0, 0, 0}
	}
	rgba := getRGBA(c)
	return []float32{
		float32(rgba.R) / 255.0,
		float32(rgba.G) / 255.0,
		float32(rgba.B) / 255.0,
		float32(rgba.A) / 255.0,
	}
}

// DrawGradientRoundedPanel draws a rounded rectangle with a vertical gradient fill, optional border, and optional subtle shadow.
func DrawGradientRoundedPanel(screen *ebiten.Image, x, y, w, h, r float32, topColor, bottomColor color.Color, borderWidth float32, borderColor color.Color, hasShadow bool) {
	if w <= 0 || h <= 0 {
		return
	}
	if r > w/2 {
		r = w / 2
	}
	if r > h/2 {
		r = h / 2
	}
	if hasShadow {
		DrawRoundedShadow(screen, x, y, w, h, r, ShadowColor, 0, 3)
	}

	initGradientPanelShader()

	if borderColor == nil {
		borderWidth = 0
	}

	op := &ebiten.DrawRectShaderOptions{}
	op.GeoM.Translate(float64(x-1), float64(y-1))
	op.Uniforms = map[string]any{
		"Origin":      []float32{x, y},
		"Size":        []float32{w, h},
		"Radius":      r,
		"TopColor":    colorToPremulVec4(topColor),
		"BottomColor": colorToPremulVec4(bottomColor),
		"BorderWidth": borderWidth,
		"BorderColor": colorToPremulVec4(borderColor),
	}
	screen.DrawRectShader(int(w+2), int(h+2), gradientPanelShader, op)
}
