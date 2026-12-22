package common

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

type testScene struct {
	initCount  int
	dirtyCount int
}

func (s *testScene) Init()                                      { s.initCount++ }
func (s *testScene) MarkDirty()                                 { s.dirtyCount++ }
func (s *testScene) Update(context *SceneContext) error         { return nil }
func (s *testScene) Draw(screen *ebiten.Image, _ *SceneContext) {}

func TestSceneManagerLifecycle(t *testing.T) {
	sm := NewSceneManager()
	createCount := 0
	var created *testScene

	sm.AddScene("alpha", func(ctx *SceneContext) Scene {
		createCount++
		if ctx.SceneManager != sm {
			t.Fatal("expected SceneContext.SceneManager to reference sm")
		}
		created = &testScene{}
		return created
	})

	sm.PreloadScene("alpha")
	if createCount != 1 {
		t.Fatalf("expected PreloadScene to construct scene once, got %d", createCount)
	}
	if sm.Current() != nil {
		t.Fatal("PreloadScene should not activate scene")
	}

	sm.SetScene("alpha")
	if sm.Current() != created || sm.CurrentName() != "alpha" {
		t.Fatalf("expected current scene alpha, got %q", sm.CurrentName())
	}
	if created.initCount != 1 || created.dirtyCount != 1 {
		t.Fatalf("expected Init=1 Dirty=1, got Init=%d Dirty=%d", created.initCount, created.dirtyCount)
	}

	// Second SetScene reuses cached instance and re-runs Init + MarkDirty.
	sm.SetScene("alpha")
	if createCount != 1 {
		t.Fatalf("expected cached scene reuse, got createCount=%d", createCount)
	}
	if created.initCount != 2 || created.dirtyCount != 2 {
		t.Fatalf("expected Init=2 Dirty=2, got Init=%d Dirty=%d", created.initCount, created.dirtyCount)
	}
}

func TestSceneManagerUnknownScenePanics(t *testing.T) {
	sm := NewSceneManager()
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic for unregistered scene")
		}
	}()
	sm.SetScene("missing")
}
