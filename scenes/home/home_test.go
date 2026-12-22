package home

import (
	"testing"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/common"
)

func TestCreditsSceneScrollMath(t *testing.T) {
	s := &CreditsScene{
		lineHeight: 28,
		contentLines: []creditLine{
			{text: "Title", kind: creditTitle},
			{text: "Line 1"},
			{text: "Line 2"},
		},
	}

	if got := s.maxScroll(); got != 0 {
		t.Fatalf("expected maxScroll=0 for short content, got %v", got)
	}

	// Add enough lines to exceed viewport height.
	for i := 0; i < 40; i++ {
		s.contentLines = append(s.contentLines, creditLine{kind: creditItem, text: "Extra line"})
	}

	maxS := s.maxScroll()
	if maxS <= 0 {
		t.Fatalf("expected positive maxScroll for long content, got %v", maxS)
	}

	_, barY, _, barH := s.scrollBarBounds()
	s.scrollY = 0
	thumbH, thumbYTop := s.thumbSize()
	if thumbH <= 0 || thumbH >= float64(barH) {
		t.Fatalf("expected thumbH in (0, %v), got %v", barH, thumbH)
	}
	if thumbYTop != float64(barY) {
		t.Fatalf("expected thumbY=%v at scrollY=0, got %v", barY, thumbYTop)
	}

	s.scrollY = maxS
	_, thumbYBottom := s.thumbSize()
	wantBottom := float64(barY) + (float64(barH) - thumbH)
	if thumbYBottom != wantBottom {
		t.Fatalf("expected thumbY=%v at maxScroll, got %v", wantBottom, thumbYBottom)
	}

	s.frame = common.NewCachedLayer(0, 0, 10, 10)
	s.Init()
	if !s.frame.IsDirty() {
		t.Fatal("expected Init to mark frame dirty")
	}
}
