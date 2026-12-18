package common

import (
	"encoding/json"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io/fs"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/assets"
)

// Resources is the shared synchronous resource loader backed by embedded assets.
var Resources = NewResourceLoader(assets.Assets)

// ResourceLoader provides synchronous asset loading with an image cache and
// a baked base tabletop background cache.
type ResourceLoader struct {
	fsys           fs.FS
	images         map[string]*ebiten.Image
	baseTabletopBg *ebiten.Image
}

// NewResourceLoader creates a ResourceLoader reading from fsys.
func NewResourceLoader(fsys fs.FS) *ResourceLoader {
	return &ResourceLoader{
		fsys:   fsys,
		images: make(map[string]*ebiten.Image),
	}
}

// LoadBytes reads raw file bytes from the underlying filesystem.
func (r *ResourceLoader) LoadBytes(path string) ([]byte, error) {
	return fs.ReadFile(r.fsys, path)
}

// LoadJSON reads a JSON file and unmarshals it into dst.
func (r *ResourceLoader) LoadJSON(path string, dst any) error {
	data, err := r.LoadBytes(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dst)
}

// LoadImage decodes and caches an image by path.
func (r *ResourceLoader) LoadImage(path string) (*ebiten.Image, error) {
	if img, ok := r.images[path]; ok {
		return img, nil
	}
	img, err := r.LoadImageUncached(path)
	if err != nil {
		return nil, err
	}
	r.images[path] = img
	return img, nil
}

// LoadImageUncached decodes an image without storing it in the cache.
func (r *ResourceLoader) LoadImageUncached(path string) (*ebiten.Image, error) {
	f, err := r.fsys.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	raw, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	return ebiten.NewImageFromImage(raw), nil
}

// UnloadImage deallocates and removes a single cached image, if present.
func (r *ResourceLoader) UnloadImage(path string) {
	if img, ok := r.images[path]; ok {
		img.Deallocate()
		delete(r.images, path)
	}
}

// ClearImages deallocates and clears all cached images.
func (r *ResourceLoader) ClearImages() {
	for path, img := range r.images {
		img.Deallocate()
		delete(r.images, path)
	}
}

// BaseTabletopBackground returns the cached baked walnut + lamplight/vignette base layer.
func (r *ResourceLoader) BaseTabletopBackground() *ebiten.Image {
	if r.baseTabletopBg == nil {
		r.baseTabletopBg = bakeBaseTabletopBackground()
	}
	return r.baseTabletopBg
}
