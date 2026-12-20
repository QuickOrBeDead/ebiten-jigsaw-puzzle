package common

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
)

// DirtyKind describes the minimum redraw scope required for the next frame.
type DirtyKind uint8

const (
	DirtyNone  DirtyKind = iota // No visual changes; skip drawing
	DirtyPatch                  // Only redraw a localized cached overlay patch
	DirtyFull                   // Recompose the entire scene frame cache
)

// CachedLayer owns an offscreen image, its draw transform, and a dirty flag.
// It only allocates/clears and runs render when marked dirty.
type CachedLayer struct {
	img     *ebiten.Image
	w, h    int
	dirty   bool
	drawOpt ebiten.DrawImageOptions
}

func NewCachedLayer(x, y float64, w, h int) CachedLayer {
	var opt ebiten.DrawImageOptions
	opt.GeoM.Translate(x, y)
	return CachedLayer{
		w:       w,
		h:       h,
		dirty:   true,
		drawOpt: opt,
	}
}

func (l *CachedLayer) MarkDirty()           { l.dirty = true }
func (l *CachedLayer) IsDirty() bool        { return l.img == nil || l.dirty }
func (l *CachedLayer) Image() *ebiten.Image { return l.img }

func (l *CachedLayer) Update(render func(dst *ebiten.Image)) {
	if !l.IsDirty() {
		return
	}
	if l.img == nil {
		l.img = ebiten.NewImage(l.w, l.h)
	} else {
		l.img.Clear()
	}
	render(l.img)
	l.dirty = false
}

func (l *CachedLayer) Draw(dst *ebiten.Image, render func(layer *ebiten.Image)) {
	if l.IsDirty() {
		l.Update(render)
	}
	dst.DrawImage(l.img, &l.drawOpt)
}

func (l *CachedLayer) DrawPatch(dst, bg *ebiten.Image, bgRect image.Rectangle, render func(layer *ebiten.Image)) {
	if l.IsDirty() {
		l.Update(render)
	}
	if sub := SubImageClamped(bg, bgRect); sub != nil {
		dst.DrawImage(sub, &l.drawOpt)
	}
	dst.DrawImage(l.img, &l.drawOpt)
}

func (l *CachedLayer) Dispose() {
	if l.img != nil {
		l.img.Deallocate()
		l.img = nil
	}
	l.dirty = true
}
