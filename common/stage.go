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

// PaintPatch restores background pixels under each dirty widget and redraws it.
// Returns true if at least one widget was repainted.
func (s *Stage) PaintPatch(dst, bg *ebiten.Image) bool {
	var op ebiten.DrawImageOptions
	painted := false

	for _, w := range s.widgets {
		if !w.IsDirty() {
			continue
		}
		rect := w.Bounds()
		if sub := SubImageClamped(bg, rect); sub != nil {
			op.GeoM.Reset()
			op.GeoM.Translate(float64(sub.Bounds().Min.X), float64(sub.Bounds().Min.Y))
			dst.DrawImage(sub, &op)
		}
		w.Draw(dst)
		painted = true
	}

	return painted
}
