package home

import (
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/QuickOrBeDead/ebiten-jigsaw-puzzle/common"
)

type powerController struct {
	lastInputTime time.Time
	lastMouseX    int
	lastMouseY    int
}

func newPowerController() powerController {
	return powerController{lastInputTime: time.Now()}
}

func (p *powerController) reset() {
	p.lastInputTime = time.Now()
	ebiten.SetTPS(60)
	common.SetIdleMode(false)
}

func (p *powerController) update(now time.Time, mx, my int, hasInput bool) {
	if mx != p.lastMouseX || my != p.lastMouseY {
		hasInput = true
		p.lastMouseX, p.lastMouseY = mx, my
	}
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		hasInput = true
	}

	if hasInput {
		p.lastInputTime = now
		ebiten.SetTPS(60)
		common.SetIdleMode(false)
	} else if now.Sub(p.lastInputTime) > 2*time.Second {
		ebiten.SetTPS(1)
		common.SetIdleMode(true)
	}
}
