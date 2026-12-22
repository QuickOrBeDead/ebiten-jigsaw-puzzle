package main

import (
	"testing"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/common"
)

func TestGameLayoutAndWrapGame(t *testing.T) {
	g := &Game{
		SceneManager: common.NewSceneManager(),
	}

	w, h := g.Layout(1920, 1080)
	if w != common.ScreenWidth || h != common.ScreenHeight {
		t.Fatalf("Layout() = (%d, %d), want (%d, %d)", w, h, common.ScreenWidth, common.ScreenHeight)
	}

	if wrapped := wrapGame(g); wrapped == nil {
		t.Fatal("expected non-nil wrapped game")
	}
}
