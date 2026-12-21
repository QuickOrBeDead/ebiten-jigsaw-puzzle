package common

import (
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// PowerController manages dynamic TPS scaling between active (60 TPS),
// mouse-hovering (15 TPS), and idle (1 TPS) states.
type PowerController struct {
	lastInputTime time.Time
	lastMouseX    int
	lastMouseY    int
	currentTPS    int
	idle          bool
}

// NewPowerController returns an initialized PowerController.
func NewPowerController() PowerController {
	return PowerController{lastInputTime: time.Now()}
}

// Reset wakes the controller to 60 TPS and resets the idle timer.
func (p *PowerController) Reset() {
	p.lastInputTime = time.Now()
	p.currentTPS = 60
	p.idle = false
	ebiten.SetTPS(60)
	SetIdleMode(false)
}

func (p *PowerController) setMode(tps int, idle bool) {
	if p.currentTPS != tps {
		p.currentTPS = tps
		ebiten.SetTPS(tps)
	}
	if p.idle != idle {
		p.idle = idle
		SetIdleMode(idle)
	}
}

// LastMousePos returns the last recorded cursor coordinates.
func (p *PowerController) LastMousePos() (int, int) {
	return p.lastMouseX, p.lastMouseY
}

// Update adjusts TPS based on active input, mouse movement, and idle timeout.
func (p *PowerController) Update(now time.Time, mx, my int, hasInput bool) {
	mouseMoved := mx != p.lastMouseX || my != p.lastMouseY
	if mouseMoved {
		p.lastMouseX, p.lastMouseY = mx, my
	}
	mouseClicked := ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)

	if hasInput {
		p.lastInputTime = now
		p.setMode(60, false)
	} else if mouseMoved || mouseClicked {
		p.lastInputTime = now
		p.setMode(30, false)
	} else if now.Sub(p.lastInputTime) > 2*time.Second {
		p.setMode(1, true)
	}
}
