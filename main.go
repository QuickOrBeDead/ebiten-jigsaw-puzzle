package main

import (
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/common"
	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/scenes/game"
	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/scenes/home"
	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/scenes/saves"
	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/scenes/startGame"
)

type Game struct {
	SceneManager *common.SceneManager
	gameImage    *common.GameImage
	perf         perfPlayer
	initialized  bool
}

func (g *Game) init() {
	g.perf = newPerfPlayer()
	gameImage := common.NewGameImage()
	g.gameImage = gameImage
	g.SceneManager.AddScene("loading", func(ctx *common.SceneContext) common.Scene { return home.NewLoadingScene() })
	g.SceneManager.AddScene("home", func(ctx *common.SceneContext) common.Scene { return home.NewHomeScene(ctx) })
	g.SceneManager.AddScene("saveSlots", func(ctx *common.SceneContext) common.Scene { return saves.NewSaveSlotsScene(ctx) })
	g.SceneManager.AddScene("startGame", func(ctx *common.SceneContext) common.Scene { return startGame.NewStartGameScene(gameImage, ctx) })
	g.SceneManager.AddScene("game", func(ctx *common.SceneContext) common.Scene { return game.NewGameScene(gameImage) })
	g.SceneManager.AddScene("howToPlay", func(ctx *common.SceneContext) common.Scene { return home.NewHowToPlayScene(ctx) })
	g.SceneManager.AddScene("settings", func(ctx *common.SceneContext) common.Scene { return home.NewSettingsScene(ctx) })
	g.SceneManager.AddScene("credits", func(ctx *common.SceneContext) common.Scene { return home.NewCreditsScene(ctx) })

	g.SceneManager.SetScene("loading")
}

func (g *Game) Update() error {
	if !g.initialized {
		g.init()
		g.initialized = true
	}

	updateFPS()
	if err := g.SceneManager.Update(); err != nil {
		return err
	}
	g.perf.step(g)
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.SceneManager.Draw(screen)
}

func (g *Game) Layout(_, _ int) (int, int) { return common.ScreenWidth, common.ScreenHeight }

func main() {
	ebiten.SetWindowSize(common.ScreenWidth, common.ScreenHeight)
	ebiten.SetWindowTitle("Jigsaw Puzzle")
	ebiten.SetRunnableOnUnfocused(false)

	game := &Game{
		SceneManager: common.NewSceneManager(),
	}

	if err := ebiten.RunGame(wrapGame(game)); err != nil {
		panic(err)
	}
}
