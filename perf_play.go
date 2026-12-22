package main

import (
	"log"
	"os"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/common"
	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/scenes/game"
)

type perfPlayer struct {
	enabled      bool
	fastComplete bool
	stage        int
	ticks        int
}

func newPerfPlayer() perfPlayer {
	fast := os.Getenv("JIGSAW_PERF_COMPLETE") == "1"
	return perfPlayer{
		enabled:      os.Getenv("JIGSAW_PERF_PLAY") == "1" || fast,
		fastComplete: fast,
	}
}

func (p *perfPlayer) step(g *Game) {
	if !p.enabled {
		return
	}
	p.ticks++

	switch p.stage {
	case 0:
		if g.SceneManager.CurrentName() == "home" && p.ticks >= 75 {
			log.Printf("perf_play: stage 0->1 setScene(howToPlay)")
			p.stage = 1
			p.ticks = 0
			g.SceneManager.SetScene("howToPlay")
		}
	case 1:
		if p.ticks >= 75 {
			log.Printf("perf_play: stage 1->2 setScene(settings)")
			p.stage = 2
			p.ticks = 0
			g.SceneManager.SetScene("settings")
		}
	case 2:
		if p.ticks >= 75 {
			log.Printf("perf_play: stage 2->3 setScene(credits)")
			p.stage = 3
			p.ticks = 0
			g.SceneManager.SetScene("credits")
		}
	case 3:
		if p.ticks >= 75 {
			log.Printf("perf_play: stage 3->4 setScene(saveSlots)")
			p.stage = 4
			p.ticks = 0
			g.SceneManager.SetScene("saveSlots")
		}
	case 4:
		if p.ticks >= 75 {
			log.Printf("perf_play: stage 4->5 setScene(startGame)")
			p.stage = 5
			p.ticks = 0
			common.SetActiveSave(0)
			g.SceneManager.SetScene("startGame")
		}
	case 5:
		if p.ticks >= 75 {
			img, err := common.Resources.LoadImage("pictures/hot_air_balloon.jpg")
			if err == nil {
				log.Printf("perf_play: stage 5->6 createPuzzle+setScene(game)")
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
			if p.fastComplete {
				gs.StepAutoPlayFast(p.ticks)
			} else {
				gs.StepAutoPlay(p.ticks)
			}
		}
		if p.ticks == 1 {
			log.Printf("perf_play: stage 6 first gameplay tick")
		}
	}
}
