//go:build !js

package startGame

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/sqweek/dialog"
)

func requestImageUpload(ch chan<- uploadedImageResult) {
	path, err := dialog.File().Filter("Image files", "jpg", "jpeg").Load()
	if err != nil {
		if err == dialog.Cancelled {
			return
		}
		select {
		case ch <- uploadedImageResult{err: err}:
		default:
		}
		return
	}

	img, err := loadJpegImageFromPath(path)
	name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	select {
	case ch <- uploadedImageResult{name: name, img: img, err: err}:
	default:
	}
}

func loadJpegImageFromPath(path string) (*ebiten.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	return decodeImage(file)
}
