package piece

import (
	"testing"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/common"
	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/edge"
)

func TestNewPieceGeometry(t *testing.T) {
	size := common.Size{W: 100, H: 80}

	t.Run("all flat edges", func(t *testing.T) {
		geo := NewPieceGeometry(size, 0, 0, 0, 0)
		for i, et := range geo.Edges {
			if et != edge.EdgeFlat {
				t.Errorf("edge %d: got %v, want EdgeFlat", i, et)
			}
		}
		if geo.BoxSize != size {
			t.Errorf("BoxSize: got %v, want %v", geo.BoxSize, size)
		}
		if geo.PieceSize != size {
			t.Errorf("PieceSize: got %v, want %v", geo.PieceSize, size)
		}
		if geo.Path == nil {
			t.Fatal("expected non-nil Path")
		}
	})

	t.Run("all tabs expand BoxSize and PieceSize", func(t *testing.T) {
		// top=0.5 (tab), right=0.5 (tab), bottom=0.5 (tab), left=0.5 (tab)
		geo := NewPieceGeometry(size, 0.5, 0.5, 0.5, 0.5)
		for i, et := range geo.Edges {
			if et != edge.EdgeTab {
				t.Errorf("edge %d: got %v, want EdgeTab", i, et)
			}
		}
		// Top/Bottom TabHeight = int(0.2 * 100) = 20; Left/Right TabWidth = int(0.2 * 80) = 16.
		want := common.Size{W: size.W + 16 + 16, H: size.H + 20 + 20}
		if geo.BoxSize != want {
			t.Errorf("BoxSize: got %v, want %v", geo.BoxSize, want)
		}
		if geo.PieceSize != want {
			t.Errorf("PieceSize: got %v, want %v", geo.PieceSize, want)
		}
		if geo.Path == nil {
			t.Fatal("expected non-nil Path")
		}
	})

	t.Run("blanks do not expand PieceSize", func(t *testing.T) {
		geo := NewPieceGeometry(size, -0.5, -0.5, -0.5, -0.5)
		for i, et := range geo.Edges {
			if et != edge.EdgeBlank {
				t.Errorf("edge %d: got %v, want EdgeBlank", i, et)
			}
		}
		if geo.PieceSize != size {
			t.Errorf("PieceSize: got %v, want %v", geo.PieceSize, size)
		}
		if geo.Path == nil {
			t.Fatal("expected non-nil Path")
		}
	})
}
