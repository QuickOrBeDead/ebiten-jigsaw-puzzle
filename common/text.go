package common

import (
	"image/color"
	"log"
	"strconv"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/assets"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/tinne26/etxt"
	"github.com/tinne26/etxt/cache"
	"github.com/tinne26/etxt/font"
	"golang.org/x/image/font/sfnt"
)

const (
	RobotoRegularFontName = "Roboto"
	RobotoBoldFontName    = "Roboto Bold"
)

type TextRenderer struct {
	renderer *etxt.Renderer
	font     *sfnt.Font
	color    color.Color
	align    etxt.Align
	size     float64
}

var (
	textRenderer *etxt.Renderer
	fontLibrary  *font.Library
)

func init() {
	fontLibrary = font.NewLibrary()
	loaded, skipped, err := fontLibrary.ParseAllFromFS(assets.Assets, "fonts")
	if err != nil {
		log.Fatalf("Error while loading fonts: %s", err.Error())
	}

	fontLibrary.EachFont(func(s string, f *etxt.Font) error {
		log.Printf("%s font is loaded\n", s)

		return nil
	})

	log.Printf("Loaded fonts: %d, Skipped fonts: %d\n", loaded, skipped)

	textRenderer = etxt.NewRenderer()
	glyphsCache := cache.NewDefaultCache(16 * 1024 * 1024) // 16MiB cache
	textRenderer.SetCacheHandler(glyphsCache.NewHandler())
	textRenderer.SetColor(color.RGBA{239, 91, 91, 255})
	textRenderer.SetAlign(etxt.Center)
	textRenderer.SetSize(32)
}

func NewTextRenderer(fontName string, color color.Color, size float64, align etxt.Align) *TextRenderer {
	font := getFont(fontName)

	r := &TextRenderer{
		renderer: textRenderer,
		font:     font,
		color:    color,
		align:    align,
		size:     size,
	}

	return r
}

func getFont(fontName string) *sfnt.Font {
	font := fontLibrary.GetFont(fontName)
	if font == nil {
		log.Fatalf("font '%s' not found\n", fontName)
	}
	return font
}

func (t *TextRenderer) DrawHorizontalCenter(target *ebiten.Image, text string, y int) {
	t.SetAlign(etxt.HorzCenter)
	t.Draw(target, text, target.Bounds().Dx()/2, y)
}

func (t *TextRenderer) DrawCenter(target *ebiten.Image, text string) {
	t.SetAlign(etxt.Center)
	t.Draw(target, text, target.Bounds().Dx()/2, target.Bounds().Dy()/2)
}

func (t *TextRenderer) Draw(target *ebiten.Image, text string, x, y int) {
	t.renderer.SetFont(t.font)
	t.renderer.SetColor(t.color)
	t.renderer.SetSize(t.size)
	t.renderer.SetAlign(t.align)
	t.renderer.Draw(target, text, x, y)
}

func (t *TextRenderer) SetColor(color color.Color) {
	t.color = color
}

func (t *TextRenderer) SetAlign(align etxt.Align) {
	t.align = align
}

func (t *TextRenderer) SetSize(size float64) {
	t.size = size
}

func (t *TextRenderer) SetFont(fontName string) {
	t.font = getFont(fontName)
}

// FormatIntWithCommas formats an integer with thousands separators (e.g., 12345 -> "12,345").
func FormatIntWithCommas(v int32) string {
	s := strconv.FormatInt(int64(v), 10)
	neg := len(s) > 0 && s[0] == '-'
	if neg {
		s = s[1:]
	}
	if len(s) <= 3 {
		if neg {
			return "-" + s
		}
		return s
	}
	n := len(s)
	out := make([]byte, 0, n+(n-1)/3+1)
	if neg {
		out = append(out, '-')
	}
	for i := 0; i < n; i++ {
		if i > 0 && (n-i)%3 == 0 {
			out = append(out, ',')
		}
		out = append(out, s[i])
	}
	return string(out)
}
