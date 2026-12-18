package saves

import (
	"fmt"
	"image/color"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/common"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/tinne26/etxt"
)

const totalPuzzleCount = 24

var (
	slotGoldTop     = color.RGBA{R: 246, G: 195, B: 88, A: 255}
	slotGoldBottom  = color.RGBA{R: 186, G: 116, B: 26, A: 255}
	slotGoldBorder  = color.RGBA{R: 122, G: 72, B: 16, A: 255}
	slotGoldLit     = color.RGBA{R: 255, G: 212, B: 71, A: 255}
	slotWellTop     = color.RGBA{R: 36, G: 26, B: 21, A: 255}
	slotWellBottom  = color.RGBA{R: 59, G: 43, B: 35, A: 255}
	slotWellFill    = color.RGBA{R: 45, G: 33, B: 27, A: 255}
	slotLabelColor  = color.RGBA{R: 217, G: 182, B: 132, A: 255}
	slotValueColor  = color.RGBA{R: 255, G: 248, B: 236, A: 255}
	slotSubColor    = color.RGBA{R: 92, G: 55, B: 12, A: 255}
	slotAccentGreen = color.RGBA{R: 76, G: 217, B: 100, A: 255}
	slotGreenDark   = color.RGBA{R: 36, G: 138, B: 61, A: 255}
	slotEmptyBg     = color.RGBA{R: 36, G: 26, B: 21, A: 180}
)

type slotButtons struct {
	playBtn   *common.Button
	deleteBtn *common.Button
	newBtn    *common.Button
}

type SaveSlotsScene struct {
	backBtn *common.Button
	text    *common.TextRenderer
	dialog  *newGameDialog
	buttons [common.NumSaveSlots]slotButtons
}

func NewSaveSlotsScene(context *common.SceneContext) *SaveSlotsScene {
	s := &SaveSlotsScene{
		text:   common.NewTextRenderer(common.RobotoBoldFontName, common.TitleColor, 32, etxt.Center),
		dialog: newNewGameDialog(),
		backBtn: common.NewButton(
			common.ButtonTypeNormal, common.ButtonColorSecondary, common.ButtonSizeSmall,
			20, 12, "Back",
			common.ButtonOption.WithFontSize(18),
			common.ButtonOption.WithFontColor(common.BodyTextColor),
			common.ButtonOption.WithOnClick(func() {
				context.SceneManager.SetScene("home")
			}),
		),
	}

	for i := 0; i < common.NumSaveSlots; i++ {
		idx := i
		s.buttons[i] = slotButtons{
			playBtn: common.NewButton(
				common.ButtonTypeNormal, common.ButtonColorPrimary, common.ButtonSizeNormal,
				0, 0, "Continue",
				common.ButtonOption.WithFontSize(16),
				common.ButtonOption.WithFontColor(color.White),
				common.ButtonOption.WithOnClick(func() {
					common.SetActiveSave(idx)
					context.SceneManager.SetScene("startGame")
				}),
			),
			deleteBtn: common.NewButton(
				common.ButtonTypeNormal, common.ButtonColorSecondary, common.ButtonSizeSmall,
				0, 0, "Del",
				common.ButtonOption.WithFontSize(14),
				common.ButtonOption.WithFontColor(common.ErrorColor),
				common.ButtonOption.WithOnClick(func() {
					common.DeleteSave(idx)
				}),
			),
			newBtn: common.NewButton(
				common.ButtonTypeNormal, common.ButtonColorPrimary, common.ButtonSizeNormal,
				0, 0, "New Game",
				common.ButtonOption.WithFontSize(16),
				common.ButtonOption.WithFontColor(color.White),
				common.ButtonOption.WithOnClick(func() {
					s.dialog.Open(idx)
				}),
			),
		}
	}

	return s
}

func (s *SaveSlotsScene) Init() {
	s.dialog.Close()
}

func (s *SaveSlotsScene) slotCardRect(i int) (x, y, w, h float32) {
	const sidePad float32 = 60
	const gap float32 = 24
	w = (float32(common.ScreenWidth) - 2*sidePad - 2*gap) / 3
	h = 390
	x = sidePad + float32(i)*(w+gap)
	y = (float32(common.ScreenHeight)-h)/2 + 24
	return
}

func (s *SaveSlotsScene) Update(context *common.SceneContext) error {
	if s.dialog.open {
		s.dialog.Update(context)
		if s.dialog.confirmed {
			common.StartNewSave(s.dialog.slotIdx, s.dialog.name, s.dialog.difficulty)
			s.dialog.Close()
			context.SceneManager.SetScene("startGame")
		} else if s.dialog.cancelled {
			s.dialog.Close()
		}
		return nil
	}

	s.backBtn.Update(context)
	data := common.GetSaveData()
	for i := 0; i < common.NumSaveSlots; i++ {
		if data.Slots[i].Used {
			s.buttons[i].playBtn.Update(context)
			s.buttons[i].deleteBtn.Update(context)
		} else {
			s.buttons[i].newBtn.Update(context)
		}
	}
	return nil
}

func (s *SaveSlotsScene) Draw(screen *ebiten.Image, context *common.SceneContext) {
	common.DrawLinenBackground(screen)

	const headerH float32 = 64
	common.DrawSceneHeader(screen, headerH)

	s.text.SetColor(common.TitleColor)
	s.text.SetSize(30)
	s.text.SetAlign(etxt.Center)
	s.text.Draw(screen, "Select Save Slot", common.ScreenWidth/2, 32)
	s.backBtn.Draw(screen)

	data := common.GetSaveData()
	for i := 0; i < common.NumSaveSlots; i++ {
		x, y, w, h := s.slotCardRect(i)
		slot := &data.Slots[i]
		if !slot.Used {
			s.drawEmptySlot(screen, i, x, y, w, h)
		} else {
			s.drawUsedSlot(screen, i, slot, x, y, w, h)
		}
	}

	s.dialog.Draw(screen, s.text)
}

func (s *SaveSlotsScene) drawEmptySlot(screen *ebiten.Image, idx int, x, y, w, h float32) {
	common.DrawGradientRoundedPanel(screen, x, y, w, h, 20, slotEmptyBg, slotWellTop, 2.5, slotLabelColor, false)

	cx := int(x + w/2)
	s.text.SetAlign(etxt.Center)
	s.text.SetColor(slotGoldTop)
	s.text.SetSize(44)
	s.text.Draw(screen, "+", cx, int(y+130))

	s.text.SetSize(20)
	s.text.Draw(screen, fmt.Sprintf("Slot %d — Empty", idx+1), cx, int(y+190))

	s.text.SetColor(slotLabelColor)
	s.text.SetSize(14)
	s.text.Draw(screen, "Start a new journey", cx, int(y+220))

	btn := s.buttons[idx].newBtn
	btn.X = x + (w-btn.Width())/2
	btn.Y = y + h - 84
	btn.Draw(screen)
}

func (s *SaveSlotsScene) drawUsedSlot(screen *ebiten.Image, idx int, slot *common.SaveSlot, x, y, w, h float32) {
	common.DrawGradientRoundedPanel(screen, x, y, w, h, 20, slotGoldTop, slotGoldBottom, 2.5, slotGoldBorder, true)

	const pad float32 = 20
	// Top row: Slot # + Difficulty badge
	s.text.SetAlign(etxt.Left)
	s.text.SetColor(slotSubColor)
	s.text.SetSize(12)
	s.text.Draw(screen, fmt.Sprintf("SLOT %d", idx+1), int(x+pad), int(y+28))

	badgeW := float32(118)
	badgeX := x + w - pad - badgeW
	common.DrawGradientRoundedPanel(screen, badgeX, y+15, badgeW, 26, 13, slotWellTop, slotWellBottom, 1.5, slotGoldBorder, false)
	s.text.SetAlign(etxt.Center)
	s.text.SetColor(slotGoldTop)
	s.text.SetSize(12)
	s.text.Draw(screen, fmt.Sprintf("%s • %d pcs", slot.Difficulty.Label(), slot.Difficulty.PieceCount()), int(badgeX+badgeW/2), int(y+28))

	// Save Name
	s.text.SetAlign(etxt.Left)
	s.text.SetColor(slotWellFill)
	s.text.SetSize(22)
	s.text.Draw(screen, slot.Name, int(x+pad), int(y+66))

	// Dark stats well
	wellY := y + 92
	wellW := w - 2*pad
	const wellH float32 = 170
	common.DrawGradientRoundedPanel(screen, x+pad, wellY, wellW, wellH, 14, slotWellTop, slotWellBottom, 1.5, slotGoldBorder, false)

	done := slot.CompletedCount()
	leftX := int(x + pad + 16)
	rightX := int(x + pad + wellW - 16)

	s.drawWellRow(screen, leftX, rightX, int(wellY+32), "Progress", fmt.Sprintf("%d / %d", done, totalPuzzleCount), slotValueColor)

	// Progress bar
	barX := x + pad + 16
	barY := wellY + 52
	barW := wellW - 32
	common.DrawGradientRoundedPanel(screen, barX, barY, barW, 12, 6, slotWellFill, slotWellTop, 1, slotGoldBorder, false)
	if done > 0 {
		fillW := barW * float32(done) / float32(totalPuzzleCount)
		if fillW > barW {
			fillW = barW
		}
		common.DrawGradientRoundedPanel(screen, barX, barY, fillW, 12, min(float32(6), fillW/2), slotAccentGreen, slotGreenDark, 0, nil, false)
	}

	s.drawWellRow(screen, leftX, rightX, int(wellY+100), "Total Stars", fmt.Sprintf("%d / %d", slot.TotalStars(), totalPuzzleCount*3), slotGoldLit)
	s.drawWellRow(screen, leftX, rightX, int(wellY+138), "Total Points", fmt.Sprintf("%d", slot.TotalPoints()), slotGoldLit)

	// Last played
	s.text.SetAlign(etxt.Left)
	s.text.SetColor(slotSubColor)
	s.text.SetSize(12)
	s.text.Draw(screen, formatLastPlayed(slot.LastPlayed), int(x+pad), int(wellY+wellH+24))

	// Buttons
	const btnGap float32 = 10
	playBtn := s.buttons[idx].playBtn
	delBtn := s.buttons[idx].deleteBtn
	rowY := y + h - pad - playBtn.Height()
	playBtn.X = x + pad
	playBtn.Y = rowY
	delBtn.X = x + w - pad - delBtn.Width()
	delBtn.Y = rowY + (playBtn.Height()-delBtn.Height())/2

	playBtn.Draw(screen)
	delBtn.Draw(screen)
}

func (s *SaveSlotsScene) drawWellRow(screen *ebiten.Image, leftX, rightX, y int, label, value string, valColor color.Color) {
	s.text.SetAlign(etxt.Left)
	s.text.SetColor(slotLabelColor)
	s.text.SetSize(14)
	s.text.Draw(screen, label, leftX, y)

	s.text.SetAlign(etxt.Right)
	s.text.SetColor(valColor)
	s.text.SetSize(16)
	s.text.Draw(screen, value, rightX, y)
}
