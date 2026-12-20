package common

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/tinne26/etxt"
)

type ButtonOptFunc func(*Button)

type ButtonOptionBuilder struct{}

var ButtonOption = ButtonOptionBuilder{}

func (ButtonOptionBuilder) WithFontSize(fontSize float64) ButtonOptFunc {
	return func(b *Button) {
		b.FontSize = fontSize
	}
}

func (ButtonOptionBuilder) WithFontColor(fontColor color.Color) ButtonOptFunc {
	return func(b *Button) {
		b.FontColor = fontColor
	}
}

func (ButtonOptionBuilder) WithFontName(fontName string) ButtonOptFunc {
	return func(b *Button) {
		b.FontName = fontName
	}
}

func (ButtonOptionBuilder) WithOnClick(onClickFunc func()) ButtonOptFunc {
	return func(b *Button) {
		b.OnClick = onClickFunc
	}
}

type Button struct {
	X            float32
	Y            float32
	HoverCursor  ebiten.CursorShapeType
	OnClick      func()
	FontSize     float64
	FontColor    color.Color
	FontName     string
	width        float32
	height       float32
	Label        string
	pressed      bool
	hovered      bool
	clicked      bool
	dirty        bool
	isToggle     bool
	isActive     bool
	borderColor  color.RGBA
	borderWidth  float32
	cornerRadius float32
	btnSize      ButtonSize
	btnColor     ButtonColor
	btnType      ButtonType
	text         *TextRenderer
	hitMask      *image.Alpha
	cacheItem    *buttonCacheItem
}

func NewButton(typ ButtonType, clr ButtonColor, size ButtonSize, x, y float32, label string, opts ...ButtonOptFunc) *Button {
	fontSize := 16.0
	fontColor := color.Black
	fontName := RobotoBoldFontName

	btnItem := buttonCacheManager.addImage(size, clr, typ)
	btn := &Button{
		X:            x,
		Y:            y,
		width:        btnItem.width,
		height:       btnItem.height,
		Label:        label,
		HoverCursor:  ebiten.CursorShapePointer,
		FontName:     fontName,
		FontSize:     fontSize,
		FontColor:    fontColor,
		cornerRadius: btnItem.cornerRadius,
		borderWidth:  0,
		isToggle:     typ == ButtonTypeToggle,
		isActive:     false,
		btnSize:      size,
		btnColor:     ButtonColorPrimary,
		btnType:      typ,
	}

	for _, opt := range opts {
		opt(btn)
	}

	btn.text = NewTextRenderer(btn.FontName, btn.FontColor, btn.FontSize, etxt.Center)
	btn.cacheItem = btnItem
	btn.hitMask = btnItem.hitMask

	return btn
}

func (b *Button) currentImg(isActive, hovered, pressed bool) *ebiten.Image {
	if isActive {
		if pressed {
			return b.cacheItem.pressedActiveImg
		}
		if hovered {
			return b.cacheItem.hoveredActiveImg
		}
		return b.cacheItem.normalActiveImg
	}
	if pressed {
		return b.cacheItem.pressedImg
	}
	if hovered {
		return b.cacheItem.hoveredImg
	}
	return b.cacheItem.normalImg
}

func (b *Button) Draw(screen *ebiten.Image) {
	isActive := b.btnType == ButtonTypeToggle && b.isActive
	img := b.currentImg(isActive, b.hovered, b.pressed)
	if img == nil {
		return
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(b.X), float64(b.Y))
	screen.DrawImage(img, op)

	cx := int(b.X) + int(b.width/2) + int(b.cornerRadius)
	cy := int(b.Y) + int(b.height/2)
	if b.pressed {
		cy += 1
	}
	b.text.Draw(screen, b.Label, cx, cy)
	b.dirty = false
}

func (b *Button) Bounds() image.Rectangle {
	isActive := b.btnType == ButtonTypeToggle && b.isActive
	if img := b.currentImg(isActive, b.hovered, b.pressed); img != nil {
		bounds := img.Bounds()
		return image.Rect(int(b.X), int(b.Y), int(b.X)+bounds.Dx(), int(b.Y)+bounds.Dy())
	}
	return image.Rect(int(b.X), int(b.Y), int(b.X+b.Width()), int(b.Y+b.Height()))
}

func (b *Button) IsDirty() bool {
	return b.dirty
}

func (b *Button) Width() float32 {
	return b.width + 2*b.cornerRadius
}

func (b *Button) Height() float32 {
	return b.height
}

func (b *Button) Clicked() bool {
	return b.clicked
}

func (b *Button) Hovered() bool {
	return b.hovered
}

func (b *Button) Pressed() bool {
	return b.pressed
}

func (b *Button) Update(context *SceneContext) bool {
	prevHovered := b.hovered
	prevPressed := b.pressed
	prevActive := b.isActive

	b.clicked = false
	b.hovered = b.isHovered()

	if b.hovered {
		context.Cursor = b.HoverCursor
	}

	pressed := ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	if pressed && b.hovered {
		b.pressed = true
	}

	if b.pressed && !pressed {
		if b.hovered {
			if b.btnType == ButtonTypeToggle {
				b.isActive = !b.isActive
			}
			b.clicked = true
			if AudioManager != nil {
				AudioManager.PlayClick()
			}
			if b.OnClick != nil {
				b.OnClick()
			}
		}
		b.pressed = false
	}

	changed := b.hovered != prevHovered || b.pressed != prevPressed || b.isActive != prevActive
	if changed {
		b.dirty = true
	}
	return changed
}

func (b *Button) Reset() {
	b.isActive = false
	b.hovered = false
	b.pressed = false
	b.clicked = false
	b.dirty = true
}

func (b *Button) isHovered() bool {
	mx, my := ebiten.CursorPosition()
	return b.hitMask.AlphaAt(mx-int(b.X), my-int(b.Y)).A > 0
}
