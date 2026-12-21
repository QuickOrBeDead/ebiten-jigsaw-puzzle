package common

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type ButtonSize int

const (
	ButtonSizeSmall ButtonSize = iota
	ButtonSizeNormal
	ButtonSizeBig
)

type ButtonColor int

const (
	ButtonColorPrimary ButtonColor = iota
	ButtonColorSecondary
	ButtonColorGold
	ButtonColorEmerald
)

type ButtonType int

const (
	ButtonTypeNormal ButtonType = iota
	ButtonTypeToggle
)

type buttonSizeDef struct {
	width  float32
	height float32
}

type buttonColorDef struct {
	color             color.RGBA
	bottomColor       color.RGBA
	hoverColor        color.RGBA
	hoverBottomColor  color.RGBA
	activeColor       color.RGBA
	activeBottomColor color.RGBA
	shadowColor       color.RGBA
	borderColor       color.RGBA
	borderWidth       float32
}

var buttonSizeDefs = map[ButtonSize]buttonSizeDef{
	ButtonSizeSmall:  {80, 40},
	ButtonSizeNormal: {140, 44},
	ButtonSizeBig:    {260, 60},
}

var buttonColorDefs = map[ButtonColor]buttonColorDef{
	ButtonColorPrimary: {
		color:             PrimaryColor,
		bottomColor:       color.RGBA{R: 54, G: 90, B: 65, A: 255},
		hoverColor:        PrimaryHoverColor,
		hoverBottomColor:  color.RGBA{R: 67, G: 108, B: 80, A: 255},
		activeColor:       PrimaryActiveColor,
		activeBottomColor: color.RGBA{R: 43, G: 72, B: 52, A: 255},
		shadowColor:       ShadowColor,
		borderColor:       color.RGBA{R: 33, G: 58, B: 41, A: 255},
		borderWidth:       1.5,
	},
	ButtonColorSecondary: {
		color:             color.RGBA{R: 247, G: 236, B: 218, A: 255},
		bottomColor:       color.RGBA{R: 231, G: 214, B: 186, A: 255},
		hoverColor:        color.RGBA{R: 255, G: 246, B: 232, A: 255},
		hoverBottomColor:  color.RGBA{R: 238, G: 222, B: 196, A: 255},
		activeColor:       color.RGBA{R: 231, G: 214, B: 186, A: 255},
		activeBottomColor: color.RGBA{R: 212, G: 191, B: 155, A: 255},
		shadowColor:       ShadowColor,
		borderColor:       color.RGBA{R: 128, G: 80, B: 27, A: 255},
		borderWidth:       1.5,
	},
	ButtonColorGold: {
		color:             color.RGBA{R: 246, G: 195, B: 88, A: 255},
		bottomColor:       color.RGBA{R: 186, G: 116, B: 26, A: 255},
		hoverColor:        color.RGBA{R: 255, G: 212, B: 108, A: 255},
		hoverBottomColor:  color.RGBA{R: 212, G: 140, B: 40, A: 255},
		activeColor:       color.RGBA{R: 217, G: 146, B: 43, A: 255},
		activeBottomColor: color.RGBA{R: 158, G: 95, B: 18, A: 255},
		shadowColor:       ShadowColor,
		borderColor:       color.RGBA{R: 122, G: 72, B: 16, A: 255},
		borderWidth:       1.5,
	},
	ButtonColorEmerald: {
		color:             color.RGBA{R: 73, G: 168, B: 104, A: 255},
		bottomColor:       color.RGBA{R: 42, G: 120, B: 68, A: 255},
		hoverColor:        color.RGBA{R: 87, G: 188, B: 120, A: 255},
		hoverBottomColor:  color.RGBA{R: 51, G: 140, B: 81, A: 255},
		activeColor:       color.RGBA{R: 53, G: 140, B: 82, A: 255},
		activeBottomColor: color.RGBA{R: 32, G: 93, B: 52, A: 255},
		shadowColor:       ShadowColor,
		borderColor:       color.RGBA{R: 22, G: 71, B: 39, A: 255},
		borderWidth:       1.5,
	},
}

type buttonCache struct {
	items           []*buttonCacheItem
	ids             map[buttonCacheKey]int
	index           int
	drawButtonBevel bool
}

type buttonCacheItem struct {
	path                                                *vector.Path
	hitMask                                             *image.Alpha
	normalImg, hoveredImg, pressedImg                   *ebiten.Image
	normalActiveImg, hoveredActiveImg, pressedActiveImg *ebiten.Image
	width, height, cornerRadius                         float32
}

type buttonCacheKey struct {
	size  ButtonSize
	color ButtonColor
	typ   ButtonType
}

var buttonCacheManager *buttonCache

func init() {
	buttonCacheManager = &buttonCache{
		items:           []*buttonCacheItem{},
		ids:             make(map[buttonCacheKey]int),
		index:           0,
		drawButtonBevel: false,
	}
}

func (b *buttonCache) addImage(btnSize ButtonSize, btnColor ButtonColor, btnType ButtonType) *buttonCacheItem {
	key := buttonCacheKey{size: btnSize, color: btnColor, typ: btnType}
	if id, ok := b.ids[key]; ok {
		return b.items[id]
	}

	sz := buttonSizeDefs[btnSize]
	clr := buttonColorDefs[btnColor]
	width := sz.width
	height := sz.height
	shadowClr := clr.shadowColor
	borderWidth := clr.borderWidth
	borderClr := clr.borderColor

	newId := b.index
	b.ids[key] = newId
	b.index++

	cornerRadius := float32(10)
	if btnSize == ButtonSizeBig {
		cornerRadius = 12
	}
	r := cornerRadius
	totalW := width + 2*r

	path := RoundedRectPath(1, 1, totalW-2, height-2, r)

	hitMask := CreateHitMask(int(totalW), int(height), path, false)

	imgW := int(totalW + 4)
	imgH := int(height + 6)

	createImg := func(hovered, pressed bool, baseColor color.RGBA, isActive bool) *ebiten.Image {
		img := ebiten.NewImage(imgW, imgH)
		defer img.Deallocate()
		maxOff := btnShadowOffset(pressed)
		baseAlpha := 34.0
		if pressed {
			baseAlpha = 14
		}
		for j := 1; j <= maxOff; j++ {
			alpha := uint8(baseAlpha / (1.0 + float64(j)/float64(maxOff)))
			off := float32(j)
			c := color.RGBA{shadowClr.R, shadowClr.G, shadowClr.B, alpha}
			FillPathWithColor(img, path, 0, off, c, true)
		}
		stateImg := ebiten.NewImage(imgW, imgH)
		defer stateImg.Deallocate()
		stateImg.DrawImage(img, nil)
		col := getColor(baseColor, clr.hoverColor, hovered)

		if clr.bottomColor.A > 0 {
			botCol := clr.bottomColor
			if pressed {
				botCol = clr.activeBottomColor
			} else if hovered {
				botCol = clr.hoverBottomColor
			}
			DrawGradientRoundedPanel(stateImg, 1, 1, totalW-2, height-2, r, col, botCol, 0, nil, false)
		} else if b.drawButtonBevel {
			drawButtonBevel(stateImg, 0, 0, width, height, cornerRadius, col, pressed, DefaultButtonShaderConfig)
		} else {
			FillPathWithColor(stateImg, path, 0, 0, col, true)
		}

		resultImg := ebiten.NewImage(imgW, imgH)
		resultImg.DrawImage(stateImg, nil)
		if borderWidth > 0 && !isActive {
			StrokePathWithColor(resultImg, path, 0, 0, borderWidth, borderClr, true)
		}
		if isActive {
			StrokePathWithColor(resultImg, path, 0, 0, 2, PrimaryColor, true)
		}
		return resultImg
	}

	item := &buttonCacheItem{
		path:             path,
		hitMask:          hitMask,
		normalImg:        createImg(false, false, clr.color, false),
		hoveredImg:       createImg(true, false, clr.color, false),
		pressedImg:       createImg(true, true, clr.color, false),
		normalActiveImg:  createImg(false, false, clr.activeColor, true),
		hoveredActiveImg: createImg(true, false, clr.activeColor, true),
		pressedActiveImg: createImg(true, true, clr.activeColor, true),
		cornerRadius:     cornerRadius,
		width:            width,
		height:           height,
	}

	b.items = append(b.items, item)
	return item
}

func getColor(buttonColor, hoverColor color.RGBA, isHovered bool) color.RGBA {
	baseColor := buttonColor

	hover := float32(0)
	if isHovered {
		hover = 1.
	}

	r := float32(baseColor.R) + (float32(hoverColor.R)-float32(baseColor.R))*hover
	g := float32(baseColor.G) + (float32(hoverColor.G)-float32(baseColor.G))*hover
	bl := float32(baseColor.B) + (float32(hoverColor.B)-float32(baseColor.B))*hover
	a := float32(baseColor.A) + (float32(hoverColor.A)-float32(baseColor.A))*hover
	currentColor := color.RGBA{R: uint8(r), G: uint8(g), B: uint8(bl), A: uint8(a)}
	return currentColor
}

func btnShadowOffset(isPressed bool) int {
	if isPressed {
		return 1
	}
	return 4
}
