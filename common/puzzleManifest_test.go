package common

import "testing"

func TestFindNextPuzzle(t *testing.T) {
	next, ok := FindNextPuzzle("kingfisher.jpg")
	if !ok {
		t.Fatal("expected next puzzle after kingfisher.jpg")
	}
	if next.File != "red_panda.jpg" || next.Name != "Red Panda" {
		t.Errorf("got (%q, %q), want (red_panda.jpg, Red Panda)", next.File, next.Name)
	}

	if _, ok := FindNextPuzzle("snow_leopard.jpg"); ok {
		t.Error("expected no next puzzle after final puzzle snow_leopard.jpg")
	}

	if _, ok := FindNextPuzzle(""); ok {
		t.Error("expected no next puzzle for empty key")
	}
}
