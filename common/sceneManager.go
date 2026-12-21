package common

import (
	"fmt"
	"image/color"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Scene interface {
	Update(context *SceneContext) error
	Draw(screen *ebiten.Image, context *SceneContext)
}

type InitableScene interface {
	Init()
}

type DirtyScene interface {
	MarkDirty()
}

type SceneContext struct {
	SceneManager *SceneManager
	Cursor       ebiten.CursorShapeType
}

type SceneManager struct {
	current       Scene
	currentName   string
	sceneContext  *SceneContext
	sceneCreators map[string]func(*SceneContext) Scene
	scenes        map[string]Scene
	fadeTween     Tween
	lastTick      time.Time
	fadeCache     *ebiten.Image
	fadeCaptured  bool
	fadeFinalDraw bool
	lastScreenW   int
	lastScreenH   int
	wasFocused    bool
	wasMinimized  bool
}

func NewSceneManager() *SceneManager {
	m := &SceneManager{
		sceneContext:  &SceneContext{},
		sceneCreators: map[string]func(*SceneContext) Scene{},
		scenes:        map[string]Scene{},
	}

	m.sceneContext.SceneManager = m
	return m
}

func (s *SceneManager) AddScene(name string, newSceneFunc func(*SceneContext) Scene) {
	s.sceneCreators[name] = newSceneFunc
}

// PreloadScene constructs and caches a registered scene without activating it.
func (s *SceneManager) PreloadScene(name string) {
	if _, ok := s.scenes[name]; ok {
		return
	}
	if newSceneFunc, ok := s.sceneCreators[name]; ok {
		s.scenes[name] = newSceneFunc(s.sceneContext)
	}
}

func (s *SceneManager) Current() Scene      { return s.current }
func (s *SceneManager) CurrentName() string { return s.currentName }

func (s *SceneManager) SetScene(name string) {
	SetIdleMode(false)
	ebiten.SetTPS(60)
	s.fadeTween.Start(1, 0, 0.26, EaseInOutQuad)
	s.fadeCaptured = false
	s.fadeFinalDraw = false
	s.lastTick = time.Now()
	if scene, ok := s.scenes[name]; ok {
		s.current = scene
		s.currentName = name
		if initable, ok := scene.(InitableScene); ok {
			initable.Init()
		}
		if ds, ok := scene.(DirtyScene); ok {
			ds.MarkDirty()
		}
		return
	}

	newSceneFunc, b := s.sceneCreators[name]
	if !b {
		panic(fmt.Sprintf("%s scene not found", name))
	}

	n := newSceneFunc(s.sceneContext)
	s.scenes[name] = n
	s.current = n
	s.currentName = name
	if initable, ok := n.(InitableScene); ok {
		initable.Init()
	}
	if ds, ok := n.(DirtyScene); ok {
		ds.MarkDirty()
	}
}

func (s *SceneManager) Update() error {
	now := time.Now()
	if s.lastTick.IsZero() {
		s.lastTick = now
	}
	dt := now.Sub(s.lastTick).Seconds()
	s.lastTick = now

	if s.fadeTween.Active() {
		if !s.fadeTween.Update(dt) {
			s.fadeFinalDraw = true
		}
	}

	if s.current != nil {
		s.sceneContext.Cursor = ebiten.CursorShapeDefault
		r := s.current.Update(s.sceneContext)
		ebiten.SetCursorShape(s.sceneContext.Cursor)
		if s.fadeTween.Active() {
			SetIdleMode(false)
			ebiten.SetTPS(60)
		}
		return r
	}

	return nil
}

func (s *SceneManager) Draw(screen *ebiten.Image) {
	if s.current == nil {
		return
	}
	bounds := screen.Bounds()
	focused := ebiten.IsFocused()
	minimized := ebiten.IsWindowMinimized()
	if bounds.Dx() != s.lastScreenW || bounds.Dy() != s.lastScreenH || (focused && !s.wasFocused) || (!minimized && s.wasMinimized) {
		if ds, ok := s.current.(DirtyScene); ok {
			ds.MarkDirty()
		}
	}
	s.lastScreenW, s.lastScreenH = bounds.Dx(), bounds.Dy()
	s.wasFocused, s.wasMinimized = focused, minimized

	if s.fadeTween.Active() {
		if !s.fadeCaptured {
			if s.fadeCache == nil {
				s.fadeCache = ebiten.NewImage(ScreenWidth, ScreenHeight)
			} else {
				s.fadeCache.Clear()
			}
			s.current.Draw(s.fadeCache, s.sceneContext)
			s.fadeCaptured = true
		}
		screen.DrawImage(s.fadeCache, nil)
		alpha := uint8(230 * s.fadeTween.Value())
		if alpha > 0 {
			vector.FillRect(screen, 0, 0, float32(ScreenWidth), float32(ScreenHeight), color.RGBA{R: 20, G: 13, B: 9, A: alpha}, false)
		}
		return
	}
	if s.fadeFinalDraw {
		s.fadeFinalDraw = false
		if s.fadeCache != nil {
			screen.DrawImage(s.fadeCache, nil)
			return
		}
	}
	s.current.Draw(screen, s.sceneContext)
}
