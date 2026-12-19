package saves

import (
	"fmt"
	"image/color"
	"time"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/common"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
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
	backBtn           *common.Button
	text              *common.TextRenderer
	background        *ebiten.Image
	slotsBg           *ebiten.Image
	frame             common.CachedLayer
	dialog            *newGameDialog
	buttons           [common.NumSaveSlots]slotButtons
	confirmDeleteSlot int
	confirmYesBtn     *common.Button
	confirmNoBtn      *common.Button
	lastInputTime     time.Time
	lastMouseX        int
	lastMouseY        int
}

func NewSaveSlotsScene(context *common.SceneContext) *SaveSlotsScene {
	bg := common.BuildTabletopBackground(common.TabletopProps{
		TopLeft:  "props/prop_saves_journals.png",
		BotLeft:  "props/prop_coffee.png",
		TopRight: "props/prop_box.png",
		BotRight: "props/prop_candle.png",
	}, common.TableMatX, common.TableMatY, common.TableMatW, common.TableMatH, false)

	text := common.NewTextRenderer(common.RobotoBoldFontName, common.TitleColor, 32, etxt.Center)
	common.DrawTitlePill(bg, text, "Select Save Slot", float32(common.ScreenWidth)/2, 16, 260, 44)

	s := &SaveSlotsScene{
		text:              text,
		background:        bg,
		slotsBg:           ebiten.NewImage(common.ScreenWidth, common.ScreenHeight),
		frame:             common.NewCachedLayer(0, 0, common.ScreenWidth, common.ScreenHeight),
		dialog:            newNewGameDialog(),
		confirmDeleteSlot: -1,
		lastInputTime:     time.Now(),
		confirmNoBtn: common.NewButton(
			common.ButtonTypeNormal, common.ButtonColorGold, common.ButtonSizeNormal,
			0, 0, "Cancel",
			common.ButtonOption.WithFontSize(16),
			common.ButtonOption.WithFontColor(common.TableInkDark),
		),
		confirmYesBtn: common.NewButton(
			common.ButtonTypeNormal, common.ButtonColorSecondary, common.ButtonSizeNormal,
			0, 0, "Delete",
			common.ButtonOption.WithFontSize(16),
			common.ButtonOption.WithFontColor(common.ErrorColor),
		),
		backBtn: common.NewButton(
			common.ButtonTypeNormal, common.ButtonColorGold, common.ButtonSizeSmall,
			common.TableMatX, 16, "< Home",
			common.ButtonOption.WithFontSize(17),
			common.ButtonOption.WithFontColor(common.TableInkDark),
			common.ButtonOption.WithOnClick(func() {
				context.SceneManager.SetScene("home")
			}),
		),
	}

	for i := 0; i < common.NumSaveSlots; i++ {
		idx := i
		s.buttons[i] = slotButtons{
			playBtn: common.NewButton(
				common.ButtonTypeNormal, common.ButtonColorEmerald, common.ButtonSizeNormal,
				0, 0, "Continue",
				common.ButtonOption.WithFontSize(16),
				common.ButtonOption.WithFontColor(common.TableValueColor),
				common.ButtonOption.WithOnClick(func() {
					common.SetActiveSave(idx)
					context.SceneManager.SetScene("startGame")
				}),
			),
			deleteBtn: common.NewButton(
				common.ButtonTypeNormal, common.ButtonColorSecondary, common.ButtonSizeSmall,
				0, 0, "Delete",
				common.ButtonOption.WithFontSize(14),
				common.ButtonOption.WithFontColor(common.ErrorColor),
				common.ButtonOption.WithOnClick(func() {
					s.confirmDeleteSlot = idx
					s.frame.MarkDirty()
				}),
			),
			newBtn: common.NewButton(
				common.ButtonTypeNormal, common.ButtonColorGold, common.ButtonSizeNormal,
				0, 0, "New Game",
				common.ButtonOption.WithFontSize(16),
				common.ButtonOption.WithFontColor(common.TableInkDark),
				common.ButtonOption.WithOnClick(func() {
					s.dialog.Open(idx)
					s.frame.MarkDirty()
				}),
			),
		}
	}

	s.layoutButtons()
	return s
}

func (s *SaveSlotsScene) layoutButtons() {
	const pad float32 = 20
	for i := 0; i < common.NumSaveSlots; i++ {
		x, y, w, h := s.slotCardRect(i)
		newBtn := s.buttons[i].newBtn
		newBtn.X = x + (w-newBtn.Width())/2
		newBtn.Y = y + h - 84

		playBtn := s.buttons[i].playBtn
		delBtn := s.buttons[i].deleteBtn
		rowY := y + h - pad - playBtn.Height()
		playBtn.X = x + pad
		playBtn.Y = rowY
		delBtn.X = x + w - pad - delBtn.Width()
		delBtn.Y = rowY + (playBtn.Height()-delBtn.Height())/2
	}
}

func (s *SaveSlotsScene) Init() {
	ebiten.SetScreenClearedEveryFrame(false)
	ebiten.SetVsyncEnabled(true)
	ebiten.SetTPS(60)
	common.SetIdleMode(false)
	s.lastInputTime = time.Now()

	s.dialog.Close()
	s.confirmDeleteSlot = -1
	s.frame.MarkDirty()
}

func (s *SaveSlotsScene) slotCardRect(i int) (x, y, w, h float32) {
	sidePad := common.TableMatX + 20
	const gap float32 = 16
	w = (float32(common.ScreenWidth) - 2*sidePad - 2*gap) / 3
	h = 390
	x = sidePad + float32(i)*(w+gap)
	y = common.TableMatY + (common.TableMatH-h)/2
	return
}

func (s *SaveSlotsScene) Update(context *common.SceneContext) error {
	now := time.Now()
	mx, my := ebiten.CursorPosition()
	hasInput := ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)

	if s.confirmDeleteSlot >= 0 {
		if s.confirmNoBtn.Update(context) || s.confirmYesBtn.Update(context) {
			s.frame.MarkDirty()
			hasInput = true
		}
		if s.confirmYesBtn.Clicked() {
			common.DeleteSave(s.confirmDeleteSlot)
			s.confirmDeleteSlot = -1
			s.frame.MarkDirty()
			hasInput = true
		} else if s.confirmNoBtn.Clicked() || inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			s.confirmDeleteSlot = -1
			s.frame.MarkDirty()
			hasInput = true
		}
		s.updatePowerMode(now, mx, my, hasInput)
		return nil
	}
	if s.dialog.open {
		if s.dialog.Update(context) {
			s.frame.MarkDirty()
			hasInput = true
		}
		if s.dialog.confirmed {
			common.StartNewSave(s.dialog.slotIdx, s.dialog.name, s.dialog.difficulty)
			s.dialog.Close()
			s.frame.MarkDirty()
			context.SceneManager.SetScene("startGame")
			return nil
		} else if s.dialog.cancelled {
			s.dialog.Close()
			s.frame.MarkDirty()
		}
		s.updatePowerMode(now, mx, my, hasInput)
		return nil
	}

	if s.backBtn.Update(context) {
		hasInput = true
	}
	data := common.GetSaveData()
	for i := 0; i < common.NumSaveSlots; i++ {
		if data.Slots[i].Used {
			if s.buttons[i].playBtn.Update(context) {
				hasInput = true
			}
			if s.buttons[i].deleteBtn.Update(context) {
				hasInput = true
			}
		} else {
			if s.buttons[i].newBtn.Update(context) {
				hasInput = true
			}
		}
	}

	s.updatePowerMode(now, mx, my, hasInput)
	return nil
}

func (s *SaveSlotsScene) updatePowerMode(now time.Time, mx, my int, hasInput bool) {
	if mx != s.lastMouseX || my != s.lastMouseY {
		hasInput = true
		s.lastMouseX, s.lastMouseY = mx, my
	}

	if hasInput {
		s.lastInputTime = now
		ebiten.SetTPS(60)
		common.SetIdleMode(false)
	} else if now.Sub(s.lastInputTime) > 2*time.Second {
		ebiten.SetTPS(1)
		common.SetIdleMode(true)
	}
}

func (s *SaveSlotsScene) MarkDirty() {
	s.frame.MarkDirty()
}

func (s *SaveSlotsScene) Draw(screen *ebiten.Image, context *common.SceneContext) {
	if s.frame.IsDirty() {
		s.frame.Draw(screen, s.renderFrame)
		return
	}

	if s.confirmDeleteSlot >= 0 || s.dialog.open {
		return
	}

	dst := s.frame.Image()
	painted := paintSlotButtonPatch(dst, s.slotsBg, s.backBtn)
	data := common.GetSaveData()
	for i := 0; i < common.NumSaveSlots; i++ {
		if data.Slots[i].Used {
			if paintSlotButtonPatch(dst, s.slotsBg, s.buttons[i].playBtn) {
				painted = true
			}
			if paintSlotButtonPatch(dst, s.slotsBg, s.buttons[i].deleteBtn) {
				painted = true
			}
		} else {
			if paintSlotButtonPatch(dst, s.slotsBg, s.buttons[i].newBtn) {
				painted = true
			}
		}
	}

	if painted {
		screen.DrawImage(dst, nil)
	}
}

func (s *SaveSlotsScene) renderFrame(dst *ebiten.Image) {
	s.bakeSlotsBg()
	dst.DrawImage(s.slotsBg, nil)
	s.backBtn.Draw(dst)

	data := common.GetSaveData()
	for i := 0; i < common.NumSaveSlots; i++ {
		if data.Slots[i].Used {
			s.buttons[i].playBtn.Draw(dst)
			s.buttons[i].deleteBtn.Draw(dst)
		} else {
			s.buttons[i].newBtn.Draw(dst)
		}
	}

	s.dialog.Draw(dst, s.text)
	if s.confirmDeleteSlot >= 0 && s.confirmDeleteSlot < common.NumSaveSlots {
		s.drawDeleteConfirm(dst, &data.Slots[s.confirmDeleteSlot])
	}
}

func (s *SaveSlotsScene) bakeSlotsBg() {
	s.slotsBg.Clear()
	s.slotsBg.DrawImage(s.background, nil)

	data := common.GetSaveData()
	for i := 0; i < common.NumSaveSlots; i++ {
		x, y, w, h := s.slotCardRect(i)
		slot := &data.Slots[i]
		if !slot.Used {
			s.drawEmptySlot(s.slotsBg, i, x, y, w, h)
		} else {
			s.drawUsedSlot(s.slotsBg, i, slot, x, y, w, h)
		}
	}
}

func paintSlotButtonPatch(dst, bg *ebiten.Image, btn *common.Button) bool {
	if !btn.IsDirty() {
		return false
	}
	rect := btn.Bounds()
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(float64(rect.Min.X), float64(rect.Min.Y))
	dst.DrawImage(bg.SubImage(rect).(*ebiten.Image), &op)
	btn.Draw(dst)
	return true
}

func (s *SaveSlotsScene) drawDeleteConfirm(screen *ebiten.Image, slot *common.SaveSlot) {
	vector.FillRect(screen, 0, 0, float32(common.ScreenWidth), float32(common.ScreenHeight), color.NRGBA{R: 12, G: 7, B: 4, A: 175}, false)

	const cw float32 = 430
	const ch float32 = 205
	cx := (float32(common.ScreenWidth) - cw) / 2
	cy := (float32(common.ScreenHeight) - ch) / 2
	common.DrawGradientRoundedPanel(screen, cx, cy, cw, ch, 16, common.TableParchTop, common.TableParchBot, 2.5, common.TableGoldBorder, true)

	s.text.SetAlign(etxt.Center)
	s.text.SetColor(common.TableInkDark)
	s.text.SetSize(22)
	s.text.Draw(screen, "Delete Save Slot?", common.ScreenWidth/2, int(cy+42))

	s.text.SetColor(common.TableInkScore)
	s.text.SetSize(15)
	s.text.Draw(screen, fmt.Sprintf(`Delete "%s"? This cannot be undone.`, slot.Name), common.ScreenWidth/2, int(cy+86))

	const gap float32 = 16
	totalW := s.confirmNoBtn.Width() + gap + s.confirmYesBtn.Width()
	btnY := cy + ch - 24 - s.confirmNoBtn.Height()
	s.confirmNoBtn.X = cx + (cw-totalW)/2
	s.confirmNoBtn.Y = btnY
	s.confirmYesBtn.X = s.confirmNoBtn.X + s.confirmNoBtn.Width() + gap
	s.confirmYesBtn.Y = btnY

	s.confirmNoBtn.Draw(screen)
	s.confirmYesBtn.Draw(screen)
}

func (s *SaveSlotsScene) drawEmptySlot(screen *ebiten.Image, idx int, x, y, w, h float32) {
	common.DrawGradientRoundedPanel(screen, x, y, w, h, 20, slotEmptyBg, slotWellTop, 0, nil, false)
	common.DrawDashedRoundedRect(screen, x+1, y+1, w-2, h-2, 19, common.TableMatBorder)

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
