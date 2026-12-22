package startGame

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func TestTitleCase(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"", ""},
		{"animals", "Animals"},
		{"nature", "Nature"},
		{"A", "A"},
	}

	for _, tc := range tests {
		if got := titleCase(tc.in); got != tc.want {
			t.Errorf("titleCase(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestLoadPuzzleManifest(t *testing.T) {
	m, err := loadPuzzleManifest("pictures")
	if err != nil {
		t.Fatalf("loadPuzzleManifest(pictures) failed: %v", err)
	}
	if len(m.Categories) == 0 || len(m.Puzzles) == 0 {
		t.Fatalf("expected non-empty categories and puzzles, got %d categories, %d puzzles", len(m.Categories), len(m.Puzzles))
	}
}

func TestDecodeImage(t *testing.T) {
	var buf bytes.Buffer
	src := image.NewRGBA(image.Rect(0, 0, 8, 8))
	src.Set(0, 0, color.RGBA{R: 255, A: 255})
	if err := png.Encode(&buf, src); err != nil {
		t.Fatalf("png.Encode failed: %v", err)
	}

	img, err := decodeImage(&buf)
	if err != nil {
		t.Fatalf("decodeImage valid PNG failed: %v", err)
	}
	if img.Bounds().Dx() != 8 || img.Bounds().Dy() != 8 {
		t.Fatalf("unexpected decoded bounds: %v", img.Bounds())
	}

	if _, err := decodeImage(bytes.NewReader([]byte("not an image"))); err == nil {
		t.Fatal("expected error for invalid image bytes")
	}
}
