package common

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
)

// Widget represents a drawable UI element managed by a Stage.
type Widget interface {
	Bounds() image.Rectangle
	Update(ctx *SceneContext) bool
	Draw(dst *ebiten.Image)
	IsDirty() bool
}

// Stage updates widgets and repaints only dirty widget regions during idle frames.
type Stage struct {
	widgets []Widget
}

func (s *Stage) Add(w Widget) {
	s.widgets = append(s.widgets, w)
}

func (s *Stage) Update(ctx *SceneContext) bool {
	changed := false
	for _, w := range s.widgets {
		if w.Update(ctx) {
			changed = true
		}
	}
	return changed
}

// DrawAll draws every widget onto dst (used during full frame recomposition).
func (s *Stage) DrawAll(dst *ebiten.Image) {
	for _, w := range s.widgets {
		w.Draw(dst)
	}
}

// PaintWidgetPatch restores background pixels under w if w is dirty and redraws it.
// Returns true if w was repainted.
func PaintWidgetPatch(dst, bg *ebiten.Image, w Widget) bool {
	if !w.IsDirty() {
		return false
	}
	if sub := SubImageClamped(bg, w.Bounds()); sub != nil {
		var op ebiten.DrawImageOptions
		op.GeoM.Translate(float64(sub.Bounds().Min.X), float64(sub.Bounds().Min.Y))
		dst.DrawImage(sub, &op)
	}
	w.Draw(dst)
	return true
}

// PaintPatchTo restores background pixels under each dirty widget onto frameImg,
// redraws the widget onto frameImg, and copies only those dirty widget regions to screen.
// Returns true if at least one widget was repainted.
func (s *Stage) PaintPatchTo(frameImg, bg, screen *ebiten.Image) bool {
	painted := false
	for _, w := range s.widgets {
		if !PaintWidgetPatch(frameImg, bg, w) {
			continue
		}
		if sub := SubImageClamped(frameImg, w.Bounds()); sub != nil {
			var op ebiten.DrawImageOptions
			op.GeoM.Translate(float64(sub.Bounds().Min.X), float64(sub.Bounds().Min.Y))
			screen.DrawImage(sub, &op)
		}
		painted = true
	}
	return painted
}

// PaintPatch restores background pixels under each dirty widget and redraws it.
// Returns true if at least one widget was repainted.
func (s *Stage) PaintPatch(dst, bg *ebiten.Image) bool {
	painted := false
	for _, w := range s.widgets {
		if PaintWidgetPatch(dst, bg, w) {
			painted = true
		}
	}
	return painted
}
