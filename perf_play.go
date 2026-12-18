package main

import (
	"os"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/common"
	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/scenes/game"
)

type perfPlayer struct {
	enabled bool
	stage   int
	ticks   int
}

func newPerfPlayer() perfPlayer {
	return perfPlayer{enabled: os.Getenv("JIGSAW_PERF_PLAY") == "1"}
}

func (p *perfPlayer) step(g *Game) {
	if !p.enabled {
		return
	}
	p.ticks++

	switch p.stage {
	case 0:
		if g.SceneManager.CurrentName() == "home" && p.ticks >= 20 {
			p.stage = 1
			p.ticks = 0
			g.SceneManager.SetScene("howToPlay")
		}
	case 1:
		if p.ticks >= 15 {
			p.stage = 2
			p.ticks = 0
			g.SceneManager.SetScene("settings")
		}
	case 2:
		if p.ticks >= 15 {
			p.stage = 3
			p.ticks = 0
			g.SceneManager.SetScene("credits")
		}
	case 3:
		if p.ticks >= 15 {
			p.stage = 4
			p.ticks = 0
			g.SceneManager.SetScene("saveSlots")
		}
	case 4:
		if p.ticks >= 15 {
			p.stage = 5
			p.ticks = 0
			common.SetActiveSave(0)
			g.SceneManager.SetScene("startGame")
		}
	case 5:
		if p.ticks >= 20 {
			img, err := common.Resources.LoadImage("pictures/hot_air_balloon.jpg")
			if err == nil {
				g.gameImage.SetPuzzleKey("hot_air_balloon.jpg")
				g.gameImage.SetPieceCount(60)
				g.gameImage.SetImage("Hot Air Balloon", img)
				p.stage = 6
				p.ticks = 0
				g.SceneManager.SetScene("game")
			}
		}
	case 6:
		if gs, ok := g.SceneManager.Current().(*game.GameScene); ok {
			gs.StepAutoPlay(p.ticks)
		}
	}
}
