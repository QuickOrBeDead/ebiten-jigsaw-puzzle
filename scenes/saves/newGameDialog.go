package saves

import (
	"image/color"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/common"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/tinne26/etxt"
)

const maxSaveNameLen = 20

type newGameDialog struct {
	open       bool
	slotIdx    int
	name       string
	difficulty common.Difficulty
	cancelBtn  *common.Button
	startBtn   *common.Button
	confirmed  bool
	cancelled  bool
	cursorTick int
}

var diffOptions = [3]common.Difficulty{
	common.DifficultyEasy,
	common.DifficultyMedium,
	common.DifficultyHard,
}

func newNewGameDialog() *newGameDialog {
	opts := []common.ButtonOptFunc{
		common.ButtonOption.WithFontSize(16),
		common.ButtonOption.WithFontColor(common.BodyTextColor),
	}
	return &newGameDialog{
		difficulty: common.DifficultyEasy,
		cancelBtn: common.NewButton(
			common.ButtonTypeNormal, common.ButtonColorSecondary, common.ButtonSizeNormal,
			0, 0, "Cancel", opts...,
		),
		startBtn: common.NewButton(
			common.ButtonTypeNormal, common.ButtonColorPrimary, common.ButtonSizeNormal,
			0, 0, "Start Game",
			common.ButtonOption.WithFontSize(16),
			common.ButtonOption.WithFontColor(color.White),
		),
	}
}

func (d *newGameDialog) Open(slotIdx int) {
	d.open = true
	d.slotIdx = slotIdx
	d.name = "Save " + string(rune('1'+slotIdx))
	d.difficulty = common.DifficultyEasy
	d.confirmed = false
	d.cancelled = false
	d.cursorTick = 0
}

func (d *newGameDialog) Close() {
	d.open = false
}

func (d *newGameDialog) layout() (cardX, cardY, cardW, cardH float32, diffRects [3]struct{ x, y, w, h float32 }) {
	cardW = 500
	cardH = 340
	cardX = (float32(common.ScreenWidth) - cardW) / 2
	cardY = (float32(common.ScreenHeight) - cardH) / 2

	const pad float32 = 24
	const gap float32 = 10
	dw := (cardW - 2*pad - 2*gap) / 3
	dy := cardY + 178
	const dh float32 = 74
	for i := 0; i < 3; i++ {
		diffRects[i] = struct{ x, y, w, h float32 }{
			x: cardX + pad + float32(i)*(dw+gap),
			y: dy,
			w: dw,
			h: dh,
		}
	}

	const btnGap float32 = 12
	totalBtnW := d.cancelBtn.Width() + btnGap + d.startBtn.Width()
	bx := cardX + (cardW-totalBtnW)/2
	by := cardY + cardH - pad - d.startBtn.Height()
	d.cancelBtn.X = bx
	d.cancelBtn.Y = by
	d.startBtn.X = bx + d.cancelBtn.Width() + btnGap
	d.startBtn.Y = by

	return
}

func (d *newGameDialog) Update(ctx *common.SceneContext) {
	if !d.open {
		return
	}
	d.confirmed = false
	d.cancelled = false
	d.cursorTick++

	// Handle text input
	for _, r := range ebiten.AppendInputChars(nil) {
		if r >= 32 && r != 127 && utf8.RuneCountInString(d.name) < maxSaveNameLen {
			d.name += string(r)
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyBackspace) && len(d.name) > 0 {
		_, size := utf8.DecodeLastRuneInString(d.name)
		d.name = d.name[:len(d.name)-size]
	}

	_, _, _, _, diffRects := d.layout()
	mx, my := ebiten.CursorPosition()
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		for i, r := range diffRects {
			if float32(mx) >= r.x && float32(mx) <= r.x+r.w && float32(my) >= r.y && float32(my) <= r.y+r.h {
				d.difficulty = diffOptions[i]
			}
		}
	}

	d.cancelBtn.Update(ctx)
	d.startBtn.Update(ctx)
	if d.cancelBtn.Clicked() || inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		d.cancelled = true
	}
	if d.startBtn.Clicked() || inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
		d.name = strings.TrimSpace(d.name)
		d.confirmed = true
	}
}

func (d *newGameDialog) Draw(screen *ebiten.Image, text *common.TextRenderer) {
	if !d.open {
		return
	}

	vector.FillRect(screen, 0, 0, float32(common.ScreenWidth), float32(common.ScreenHeight), color.RGBA{R: 20, G: 13, B: 9, A: 170}, false)

	cardX, cardY, cardW, cardH, diffRects := d.layout()
	common.DrawGradientRoundedPanel(screen, cardX, cardY, cardW, cardH, 20, slotGoldTop, slotGoldBottom, 2.5, slotGoldBorder, true)

	centerX := int(cardX + cardW/2)
	text.SetAlign(etxt.Center)
	text.SetColor(slotWellFill)
	text.SetSize(24)
	text.Draw(screen, "New Game — Slot "+string(rune('1'+d.slotIdx)), centerX, int(cardY+38))

	text.SetColor(slotSubColor)
	text.SetSize(13)
	text.Draw(screen, "Choose a name and puzzle difficulty", centerX, int(cardY+62))

	const pad float32 = 24
	// Save Name input
	text.SetAlign(etxt.Left)
	text.SetColor(slotSubColor)
	text.SetSize(12)
	text.Draw(screen, "SAVE NAME", int(cardX+pad), int(cardY+92))

	inputY := cardY + 102
	inputW := cardW - 2*pad
	common.DrawGradientRoundedPanel(screen, cardX+pad, inputY, inputW, 42, 12, slotWellTop, slotWellBottom, 2, slotGoldBorder, false)

	displayName := d.name
	if (d.cursorTick/30)%2 == 0 {
		displayName += "|"
	}
	text.SetColor(slotValueColor)
	text.SetSize(16)
	text.Draw(screen, displayName, int(cardX+pad+14), int(inputY+21))

	text.SetAlign(etxt.Right)
	text.SetColor(slotLabelColor)
	text.SetSize(11)
	text.Draw(screen, string(rune('0'+utf8.RuneCountInString(d.name)/10))+string(rune('0'+utf8.RuneCountInString(d.name)%10))+" / 20", int(cardX+pad+inputW-12), int(inputY+21))

	// Difficulty cards
	text.SetAlign(etxt.Left)
	text.SetColor(slotSubColor)
	text.SetSize(12)
	text.Draw(screen, "DIFFICULTY", int(cardX+pad), int(cardY+166))

	for i, diff := range diffOptions {
		r := diffRects[i]
		selected := d.difficulty == diff
		border := slotGoldBorder
		var bw float32 = 2
		if selected {
			border = slotAccentGreen
			bw = 3
		}
		common.DrawGradientRoundedPanel(screen, r.x, r.y, r.w, r.h, 14, slotWellTop, slotWellBottom, bw, border, false)

		text.SetAlign(etxt.Center)
		if selected {
			text.SetColor(slotAccentGreen)
		} else {
			text.SetColor(slotValueColor)
		}
		text.SetSize(16)
		text.Draw(screen, diff.Label(), int(r.x+r.w/2), int(r.y+28))

		text.SetColor(slotLabelColor)
		text.SetSize(13)
		text.Draw(screen, formatPieces(diff.PieceCount()), int(r.x+r.w/2), int(r.y+52))
	}

	d.cancelBtn.Draw(screen)
	d.startBtn.Draw(screen)
}

func formatPieces(n int) string {
	switch n {
	case 60:
		return "60 pieces"
	case 90:
		return "90 pieces"
	case 120:
		return "120 pieces"
	default:
		return ""
	}
}

func formatLastPlayed(ts int64) string {
	if ts <= 0 {
		return "Never played"
	}
	t := time.Unix(ts, 0)
	return "Last played: " + t.Format("Jan 2, 2006 15:04")
}
