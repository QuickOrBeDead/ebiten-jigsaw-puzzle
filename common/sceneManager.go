package common

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
)

type Scene interface {
	Update(context *SceneContext) error
	Draw(screen *ebiten.Image, context *SceneContext)
}

type InitableScene interface {
	Init()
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
	if scene, ok := s.scenes[name]; ok {
		s.current = scene
		s.currentName = name
		if initable, ok := scene.(InitableScene); ok {
			initable.Init()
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
}

func (s *SceneManager) Update() error {
	if s.current != nil {
		s.sceneContext.Cursor = ebiten.CursorShapeDefault
		r := s.current.Update(s.sceneContext)
		ebiten.SetCursorShape(s.sceneContext.Cursor)
		return r
	}

	return nil
}

func (s *SceneManager) Draw(screen *ebiten.Image) {
	if s.current != nil {
		s.current.Draw(screen, s.sceneContext)
	}
}
